// Package doctor checks that every niriban component is installed and reporting.
package doctor

import (
	"context"
	"fmt"
	"github.com/jmeekerdev/niriban/internal/remind"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"syscall"
	"time"

	"github.com/jmeekerdev/niriban/internal/collect/idle"
	"github.com/jmeekerdev/niriban/internal/collect/logind"
	"github.com/jmeekerdev/niriban/internal/collect/niri"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/store"
)

// Level is a check outcome.
type Level string

const (
	OK   Level = "ok"
	Warn Level = "warn"
	Fail Level = "FAIL"
)

// Result is one check's outcome.
type Result struct {
	Level  Level
	Name   string
	Detail string
}

// Env is what the checks inspect.
type Env struct {
	Paths         config.Paths
	Config        config.Config
	NiriSocket    string
	WaylandSocket string
	LogindAddress string // D-Bus address; empty means the system bus
	Now           time.Time
}

// Run executes every check in order.
func Run(ctx context.Context, env Env) []Result {
	var out []Result
	add := func(l Level, name, format string, args ...any) {
		out = append(out, Result{l, name, fmt.Sprintf(format, args...)})
	}
	checkNiri(ctx, env, add)
	checkIdle(ctx, env, add)
	checkLogind(ctx, env, add)
	checkPipewire(env, add)
	checkDaemon(env, add)
	checkHTTP(ctx, env, add)
	checkShared(env, add)
	checkStore(ctx, env, add)
	checkJira(env, add)
	checkTemplates(env, add)
	checkReminders(env, add)
	return out
}

type adder func(l Level, name, format string, args ...any)

func checkNiri(ctx context.Context, env Env, add adder) {
	if env.NiriSocket == "" {
		add(Fail, "niri", "NIRI_SOCKET is not set (is niri's environment imported into the systemd user session?)")
		return
	}
	var v struct {
		Version string `json:"Version"`
	}
	if err := niri.Request(ctx, env.NiriSocket, "Version", &v); err != nil {
		add(Fail, "niri", "cannot query %s: %v", env.NiriSocket, err)
		return
	}
	add(OK, "niri", "niri %s", v.Version)
}

func checkIdle(ctx context.Context, env Env, add adder) {
	mode := env.Config.IdleSource
	if mode == idle.ModeNone {
		add(Warn, "idle", "disabled (idle_source = none)")
		return
	}
	if mode == idle.ModeAuto || mode == idle.ModeWayland {
		v, err := idle.Probe(ctx, env.WaylandSocket)
		switch {
		case err == nil && v >= 2:
			add(OK, "idle", "wayland input idle (ext_idle_notifier_v1 v%d, ignores inhibitors)", v)
			return
		case mode == idle.ModeWayland && err != nil:
			add(Fail, "idle", "cannot reach compositor at %s: %v", env.WaylandSocket, err)
			return
		case mode == idle.ModeWayland:
			add(Fail, "idle", "compositor offers ext_idle_notifier_v1 v%d; input idle needs v2", v)
			return
		}
	}
	if len(env.Config.SwayidleCommand) == 0 {
		add(Fail, "idle", "no input-idle support and swayidle_command is empty")
		return
	}
	if _, err := exec.LookPath(env.Config.SwayidleCommand[0]); err != nil {
		add(Fail, "idle", "no input-idle support and %s not found in PATH", env.Config.SwayidleCommand[0])
		return
	}
	add(Warn, "idle", "using swayidle; idle inhibitors (video, keep-awake) will hide away time")
}

// checkPipewire looks for pw-dump, which reveals a browser holding the mic during a call.
func checkJira(env Env, add adder) {
	j := env.Config.Jira
	if !j.Enabled() {
		return
	}
	if _, err := j.Token(); err != nil {
		add(Fail, "jira", "%v", err)
		return
	}
	add(OK, "jira", "%s as %s", j.URL, j.Email)
}

// checkTemplates names template files `jira open` would skip; good templates need no line.
func checkTemplates(env Env, add adder) {
	ts, err := config.LoadTemplates(env.Paths.TemplatesDir())
	if err != nil {
		add(Warn, "templates", "%d read; %v", len(ts), err)
	}
}

// checkReminders warns when reminders.toml can't be used; the daemon then keeps the defaults.
func checkReminders(env Env, add adder) {
	if _, _, err := remind.Load(env.Paths.RemindersFile()); err != nil {
		add(Warn, "reminders", "%v", err)
	}
}

func checkPipewire(env Env, add adder) {
	cmd := env.Config.PipewireArgv()
	if len(cmd) == 0 {
		add(Warn, "pipewire", "pipewire_command is empty; meetings are detected from sound and the browser extension only")
		return
	}
	if _, err := exec.LookPath(cmd[0]); err != nil {
		add(Warn, "pipewire", "%s not found; meetings are detected from sound and the browser extension only", cmd[0])
		return
	}
	add(OK, "pipewire", "mic/camera capture via %s", cmd[0])
}

func checkLogind(ctx context.Context, env Env, add adder) {
	session, locked, err := logind.Status(ctx, env.LogindAddress, os.Getuid())
	if err != nil {
		add(Warn, "logind", "lock and suspend will not be recorded: %v", err)
		return
	}
	add(OK, "logind", "session %s (locked: %v); lock events need a locker that reports to logind", session, locked)
}

func checkDaemon(env Env, add adder) {
	c, err := net.DialTimeout("unix", env.Paths.UserSocket(), time.Second)
	if err != nil {
		add(Fail, "daemon", "not listening on %s: %v", env.Paths.UserSocket(), err)
		return
	}
	c.Close()
	add(OK, "daemon", "listening on %s", env.Paths.UserSocket())
}

func checkHTTP(ctx context.Context, env Env, add adder) {
	tok, err := config.LoadToken(env.Paths.TokenFile())
	if err != nil {
		add(Fail, "extension endpoint", "token: %v", err)
		return
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://"+env.Config.HTTPAddr+"/v1/ping", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		add(Fail, "extension endpoint", "%v", err)
		return
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		add(Fail, "extension endpoint", "ping returned %s", resp.Status)
		return
	}
	add(OK, "extension endpoint", "http://%s accepts the token", env.Config.HTTPAddr)
}

func checkShared(env Env, add adder) {
	st, err := os.Stat(env.Paths.SharedDir)
	if err != nil {
		add(Warn, "shared socket", "%s missing; the agent user cannot send events (one-time sudo setup)", env.Paths.SharedDir)
		return
	}
	sys := st.Sys().(*syscall.Stat_t)
	group := strconv.Itoa(int(sys.Gid))
	if g, err := user.LookupGroupId(group); err == nil {
		group = g.Name
	}
	if perm := st.Mode().Perm(); perm&0o007 != 0 || perm&0o010 == 0 {
		add(Warn, "shared socket", "%s mode %v: want group-traversable, no access for others (0710)", env.Paths.SharedDir, perm)
	}
	sock, err := os.Stat(env.Paths.SharedSocket())
	if err != nil {
		add(Fail, "shared socket", "%s not present; is the daemon running?", env.Paths.SharedSocket())
		return
	}
	add(OK, "shared socket", "%s mode %v group %s", env.Paths.SharedSocket(), sock.Mode().Perm(), group)
}

func checkStore(ctx context.Context, env Env, add adder) {
	st, err := store.Open(env.Paths.DBFile())
	if err != nil {
		add(Fail, "store", "%v", err)
		return
	}
	defer st.Close()
	if info, err := os.Stat(env.Paths.DBFile()); err == nil && info.Mode().Perm() != 0o600 {
		add(Warn, "store", "%s mode %v, want 0600", env.Paths.DBFile(), info.Mode().Perm())
	}
	seen, err := st.LastSeen(ctx)
	if err != nil {
		add(Fail, "store", "%v", err)
		return
	}
	add(OK, "store", "%s", env.Paths.DBFile())
	got := map[string]bool{}
	for _, s := range seen {
		got[s.Source] = true
		age := env.Now.Sub(s.Last).Round(time.Second)
		level := OK
		if age > 24*time.Hour {
			level = Warn
		}
		add(level, "last seen", "%-8s uid %-6d %s ago", s.Source, s.UID, age)
	}
	for _, src := range []string{"niri", "idle", "shell", "browser", "claude"} {
		if !got[src] {
			add(Warn, "last seen", "%-8s never", src)
		}
	}
}
