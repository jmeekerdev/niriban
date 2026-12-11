// Package daemon wires collectors, ingest listeners and the store into the long-running service.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/collect/idle"
	"github.com/jmeekerdev/niriban/internal/collect/logind"
	"github.com/jmeekerdev/niriban/internal/collect/niri"
	"github.com/jmeekerdev/niriban/internal/collect/pipewire"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/ingest"
	"github.com/jmeekerdev/niriban/internal/jira"
	"github.com/jmeekerdev/niriban/internal/live"
	"github.com/jmeekerdev/niriban/internal/niriws"
	"github.com/jmeekerdev/niriban/internal/remind"
	"github.com/jmeekerdev/niriban/internal/store"
	"github.com/jmeekerdev/niriban/internal/web"
)

// Daemon is the niriban service.
type Daemon struct {
	Paths         config.Paths
	Config        config.Config
	Log           *slog.Logger
	Self          string // path of the running binary, used for swayidle callbacks
	NiriSocket    string // empty disables the Niri collector
	WaylandSocket string // compositor socket for input-idle detection
	LogindAddress string // D-Bus address for lock/suspend; empty means the system bus
	DisableHTTP   bool
}

const (
	queueSize     = 4096
	stateTick     = 15 * time.Second
	nudgeFresh    = 30 * time.Minute // ask about an absence only this soon after it ends
	remindersPoll = time.Second
)

// Run serves until ctx ends. It returns an error only if startup fails.
func (d *Daemon) Run(ctx context.Context) error {
	st, err := store.Open(d.Paths.DBFile())
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer st.Close()

	redactor, err := event.NewRedactor(d.Config.Redact)
	if err != nil {
		return err
	}
	events := make(chan event.Event, queueSize)
	in := ingest.New(redactor, events, d.Log)

	opt, err := attrib.NewOptions(d.Config)
	if err != nil {
		return err
	}
	tracker, err := d.loadTracker(st, opt)
	if err != nil {
		return err
	}
	if d.Config.Nudges.Enabled {
		tracker.Nudge(d.nudgeConfig(), d.nudgeSources(st))
	}
	reminders, err := remind.Open(d.Paths.RemindersFile(), d.Paths.RemindersMemory())
	if err != nil {
		d.Log.Warn("reminders file unreadable; using defaults", "err", err)
	}
	tracker.Remind(reminders)
	hub := live.NewHub()
	stateLn, err := ingest.Listen(ingest.SocketSpec{Path: d.Paths.StateSocket(), Mode: 0o600, DirMode: 0o700})
	if err != nil {
		return fmt.Errorf("state socket: %w", err)
	}
	userLn, err := ingest.Listen(ingest.SocketSpec{Path: d.Paths.UserSocket(), Mode: 0o600, DirMode: 0o700})
	if err != nil {
		stateLn.Close()
		return fmt.Errorf("user socket: %w", err)
	}
	sharedLn := d.listenShared()
	httpSrv, httpLn, err := d.listenHTTP(in, d.webServer(st, hub, opt, in, reminders, tracker.Refresh))
	if err != nil {
		userLn.Close()
		stateLn.Close()
		if sharedLn != nil {
			sharedLn.Close()
		}
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	spawn := func(f func()) { wg.Add(1); go func() { defer wg.Done(); f() }() }

	// Recorded before any collector runs: attribution treats it as resetting idle and lock state.
	events <- internalEvent("start", map[string]any{"pid": os.Getpid()})
	spawn(func() { hub.Serve(ctx, stateLn) })
	spawn(func() { live.Run(ctx, tracker, hub, stateTick) })
	spawn(func() { in.ServeUnix(ctx, userLn, ingest.UserPolicy) })
	if sharedLn != nil {
		spawn(func() { in.ServeUnix(ctx, sharedLn, ingest.SharedPolicy) })
	}
	if httpSrv != nil {
		httpSrv.BaseContext = func(net.Listener) context.Context { return ctx } // ends open state streams on shutdown
		spawn(func() { httpSrv.Serve(httpLn) })
		spawn(func() {
			<-ctx.Done()
			sctx, c := context.WithTimeout(context.Background(), 2*time.Second)
			defer c()
			if httpSrv.Shutdown(sctx) != nil {
				httpSrv.Close()
			}
		})
	}
	if d.NiriSocket != "" {
		c := &niri.Collector{Socket: d.NiriSocket, Debounce: d.Config.TitleDebounce.Duration, Log: d.Log}
		if d.Config.Jira.RemoveEmptyWorkspaces {
			c.OnState = d.tidyWorkspaces()
		}
		spawn(func() { c.Run(ctx, events) })
	} else {
		d.Log.Warn("NIRI_SOCKET not set; window focus will not be recorded")
	}
	pw := &pipewire.Collector{Command: d.Config.PipewireArgv(), Log: d.Log}
	spawn(func() { pw.Run(ctx, events) })
	idleSource := &idle.Source{
		Mode:    d.Config.IdleSource,
		Socket:  d.WaylandSocket,
		Timeout: d.Config.IdleTimeout.Duration,
		Log:     d.Log,
		Swayidle: &idle.Runner{Command: d.Config.SwayidleCommand, Self: d.Self,
			Timeout: d.Config.IdleTimeout.Duration, Log: d.Log},
	}
	spawn(func() { idleSource.Run(ctx, events) })
	lw := &logind.Watcher{Address: d.LogindAddress, UID: os.Getuid(), Log: d.Log}
	spawn(func() { lw.Run(ctx, events) })
	spawn(func() { d.heartbeat(ctx, events) })
	spawn(func() { d.watchReminders(ctx, reminders, tracker.Refresh) })
	spawn(func() { d.retention(ctx, st) })

	d.Log.Info("niriban daemon started", "user_socket", d.Paths.UserSocket(), "shared", sharedLn != nil, "http", httpLn != nil)

	writerDone := make(chan struct{})
	go func() { defer close(writerDone); d.write(st, tracker, events) }()

	<-ctx.Done()
	wg.Wait()
	events <- internalEvent("stop", nil)
	close(events)
	<-writerDone
	d.Log.Info("niriban daemon stopped")
	return nil
}

// watchReminders picks up edits to reminders.toml made outside the web UI, e.g. by niriban-shell or by hand.
func (d *Daemon) watchReminders(ctx context.Context, e *remind.Engine, refresh func()) {
	t := time.NewTicker(remindersPoll)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			changed, err := e.Reload()
			if err != nil {
				d.Log.Warn("reminders file unreadable; keeping the last good one", "err", err)
			}
			if changed {
				refresh()
			}
		}
	}
}

// tidyWorkspaces drops the name of a ticket workspace once its last window closes, so Niri removes it.
func (d *Daemon) tidyWorkspaces() func(*niri.Tracker) {
	var td niriws.Tidier
	req := niriws.SocketAt(d.NiriSocket)
	return func(tr *niri.Tracker) {
		for _, name := range td.Emptied(tr.Workspaces(), tr.WindowsOn) {
			go func() { // off the event loop: a request waits for Niri's reply
				if err := niriws.Close(req, name); err != nil {
					d.Log.Warn("could not remove empty workspace", "name", name, "err", err)
					return
				}
				d.Log.Info("removed empty ticket workspace", "name", name)
			}()
		}
	}
}

func (d *Daemon) listenShared() *net.UnixListener {
	if _, err := os.Stat(d.Paths.SharedDir); err != nil {
		d.Log.Info("shared socket disabled (directory missing)", "dir", d.Paths.SharedDir)
		return nil
	}
	ln, err := ingest.Listen(ingest.SocketSpec{Path: d.Paths.SharedSocket(), Mode: 0o660, GroupDir: true})
	if err != nil {
		d.Log.Warn("shared socket unavailable", "err", err)
		return nil
	}
	return ln
}

// listenHTTP serves the extension endpoint under /v1/ and the web UI everywhere else.
func (d *Daemon) listenHTTP(in *ingest.Ingester, ui *web.Server) (*http.Server, net.Listener, error) {
	if d.DisableHTTP {
		return nil, nil, nil
	}
	token, err := config.EnsureToken(d.Paths.TokenFile())
	if err != nil {
		return nil, nil, fmt.Errorf("token: %w", err)
	}
	if ui.Token, err = config.EnsureToken(d.Paths.WebTokenFile()); err != nil {
		return nil, nil, fmt.Errorf("web token: %w", err)
	}
	ln, err := net.Listen("tcp", d.Config.HTTPAddr)
	if err != nil {
		return nil, nil, fmt.Errorf("http listen: %w", err)
	}
	srv := &http.Server{
		Handler:           splitHTTP(in.HTTPHandler(token, os.Getuid()), ui.Handler()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	return srv, ln, nil
}

func splitHTTP(extension, ui http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			extension.ServeHTTP(w, r)
			return
		}
		ui.ServeHTTP(w, r)
	})
}

// webServer prepares the web UI; its token is filled in when the HTTP listener starts.
func (d *Daemon) webServer(st *store.Store, hub *live.Hub, opt *attrib.Options, in *ingest.Ingester, rem *remind.Engine, refresh func()) *web.Server {
	ui := &web.Server{Store: st, Hub: hub, Opt: opt, Addr: d.Config.HTTPAddr, Now: time.Now, Log: d.Log, Reminders: rem,
		RulesFile: d.Paths.RulesFile(), FixedRules: d.Config.Rules, UserRules: d.Config.UserRules, OnRules: refresh,
		TemplatesDir: d.Paths.TemplatesDir(), JiraConfig: d.Config.Jira,
		MinReport: time.Duration(d.Config.MinReportMinutes) * time.Minute,
		Emit:      func(w event.Wire) error { return in.Accept(ingest.UserPolicy, w, os.Getuid()) },
		Open:      d.openTicket}
	if d.Config.Jira.Enabled() {
		ui.Jira, ui.FinishTickets = jiraSource{d.Config.Jira}, d.Config.Jira.FinishOnDone
	}
	return ui
}

// openTicket runs `niriban jira open KEY` so the CLI keeps owning the launch record.
func (d *Daemon) openTicket(key, template string) {
	args := []string{"jira", "open"}
	if template != "" {
		args = append(args, "-template", template)
	}
	go func() {
		out, err := exec.Command(d.Self, append(args, "--", key)...).CombinedOutput()
		if err != nil {
			d.Log.Warn("could not open ticket workspace", "key", key, "err", err, "out", strings.TrimSpace(string(out)))
		}
	}()
}

// jiraSource reads the API token on each fetch, so fixing the token file needs no restart.
type jiraSource struct{ cfg config.Jira }

func (j jiraSource) Mine() ([]jira.Issue, error) {
	c, err := j.client()
	if err != nil {
		return nil, err
	}
	return c.Mine()
}

func (j jiraSource) Finish(key string) (string, error) {
	c, err := j.client()
	if err != nil {
		return "", err
	}
	return c.Finish(key)
}

func (j jiraSource) client() (*jira.Client, error) {
	tok, err := j.cfg.Token()
	return jira.New(j.cfg.URL, j.cfg.Email, tok), err
}

func (j jiraSource) Browse(key string) string { return jira.New(j.cfg.URL, "", "").Browse(key) }

const (
	batchMax   = 256
	batchDelay = 250 * time.Millisecond
)

// write drains the event queue into the store in small batches until the channel closes.
func (d *Daemon) write(st *store.Store, tracker *live.Tracker, events <-chan event.Event) {
	batch := make([]event.Event, 0, batchMax)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := st.Insert(context.Background(), batch...); err != nil {
			d.Log.Error("store insert failed; events lost", "n", len(batch), "err", err)
		} else {
			d.applyEffects(st, batch)
			tracker.Add(batch...)
		}
		batch = batch[:0]
	}
	timer := time.NewTimer(batchDelay)
	defer timer.Stop()
	for {
		select {
		case e, ok := <-events:
			if !ok {
				flush()
				return
			}
			batch = append(batch, e)
			if len(batch) >= batchMax {
				flush()
			}
		case <-timer.C:
			flush()
			timer.Reset(batchDelay)
		}
	}
}

// loadTracker seeds live state with today's stored events, so a restart keeps the day's totals.
func (d *Daemon) loadTracker(st *store.Store, opt *attrib.Options) (*live.Tracker, error) {
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Add(-live.Lookback)
	evs, err := st.Events(context.Background(), from, now.Add(event.MaxSkew))
	if err != nil {
		return nil, fmt.Errorf("load today's events: %w", err)
	}
	t := live.NewTracker(opt, time.Duration(d.Config.MinReportMinutes)*time.Minute)
	t.Add(evs...)
	return t, nil
}

func (d *Daemon) heartbeat(ctx context.Context, events chan<- event.Event) {
	t := time.NewTicker(d.Config.HeartbeatInterval.Duration)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			select {
			case events <- internalEvent("heartbeat", nil):
			default:
			}
		}
	}
}

func (d *Daemon) retention(ctx context.Context, st *store.Store) {
	prune := func() {
		cutoff := time.Now().AddDate(0, 0, -d.Config.RetentionDays)
		n, err := st.Prune(ctx, cutoff)
		if err != nil && !errors.Is(err, context.Canceled) {
			d.Log.Warn("retention prune failed", "err", err)
		} else if n > 0 {
			d.Log.Info("pruned old events", "n", n)
		}
	}
	prune()
	t := time.NewTicker(6 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			prune()
		}
	}
}

func internalEvent(kind string, data map[string]any) event.Event {
	if data == nil {
		data = map[string]any{}
	}
	return event.Event{TS: time.Now(), Source: "daemon", Kind: kind, UID: os.Getuid(), Data: data}
}
