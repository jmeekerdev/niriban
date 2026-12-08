package niri

import (
	"context"
	"log/slog"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/procfs"
)

// Collector turns Niri's event stream into niriban events, reconnecting when Niri restarts.
type Collector struct {
	Socket   string
	Debounce time.Duration
	Log      *slog.Logger
	UIDOf    func(pid int) int
	Now      func() time.Time
}

const maxBackoff = 30 * time.Second

// Run streams events into out until ctx ends.
func (c *Collector) Run(ctx context.Context, out chan<- event.Event) {
	if c.UIDOf == nil {
		c.UIDOf = procfs.UID
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	backoff := time.Second
	for ctx.Err() == nil {
		started := c.Now()
		err := c.session(ctx, out)
		if ctx.Err() != nil {
			return
		}
		if c.Now().Sub(started) > time.Minute {
			backoff = time.Second
		}
		c.Log.Warn("niri stream ended; retrying", "err", err, "in", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

func (c *Collector) session(ctx context.Context, out chan<- event.Event) error {
	s, err := OpenStream(ctx, c.Socket)
	if err != nil {
		return err
	}
	defer s.Close()
	go func() { <-ctx.Done(); s.Close() }()

	lines := make(chan []byte)
	errc := make(chan error, 1)
	go func() {
		for {
			b, err := s.Next()
			if err != nil {
				errc <- err
				return
			}
			lines <- append([]byte(nil), b...)
		}
	}()

	tr := NewTracker()
	deb := &Debouncer{Delay: c.Debounce}
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errc:
			return err
		case line := <-lines:
			changes, err := tr.Apply(line)
			if err != nil {
				c.Log.Debug("skipping niri event", "err", err)
				continue
			}
			for _, ch := range changes {
				out <- c.lifecycleEvent(ch)
			}
			if !tr.Ready() {
				continue
			}
			if f, ok := deb.Observe(tr.Focused(), c.Now()); ok {
				out <- c.focusEvent(f)
			}
		case <-timer.C:
			if f, ok := deb.Tick(c.Now()); ok {
				out <- c.focusEvent(f)
			}
		}
		if dl, ok := deb.Deadline(); ok {
			timer.Reset(max(dl.Sub(c.Now()), 0))
		}
	}
}

func (c *Collector) focusEvent(f *Focus) event.Event {
	e := event.Event{TS: c.Now(), Source: "niri", UID: event.UnknownUID}
	if f == nil {
		e.Kind = "unfocus"
		e.Data = map[string]any{}
		return e
	}
	e.Kind = "focus"
	e.UID = c.UIDOf(f.PID)
	e.Data = map[string]any{
		"window_id": f.WindowID, "app_id": f.AppID, "title": f.Title, "pid": f.PID, "floating": f.Floating,
		"workspace_id": f.WorkspaceID, "workspace_idx": f.WorkspaceIdx, "workspace_name": f.WorkspaceName, "output": f.Output,
	}
	return e
}

func (c *Collector) lifecycleEvent(ch Change) event.Event {
	w := ch.Window
	e := event.Event{TS: c.Now(), Source: "niri", UID: event.UnknownUID, Data: map[string]any{"window_id": w.ID}}
	if ch.Kind == Closed {
		e.Kind = "window_close"
		return e
	}
	e.Kind = "window_open"
	e.Data["app_id"] = deref(w.AppID)
	e.Data["title"] = deref(w.Title)
	if w.PID != nil {
		e.Data["pid"] = *w.PID
		e.UID = c.UIDOf(*w.PID)
	}
	if w.WorkspaceID != nil {
		e.Data["workspace_id"] = *w.WorkspaceID
	}
	return e
}
