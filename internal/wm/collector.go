package wm

import (
	"context"
	"log/slog"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/procfs"
	"github.com/jmeekerdev/niriban/internal/retry"
)

// Collector turns a compositor's event stream into niriban events, reconnecting when it restarts.
type Collector struct {
	Compositor Compositor
	Debounce   time.Duration
	Log        *slog.Logger
	UIDOf      func(pid int) int
	Now        func() time.Time
	OnState    func(*Tracker) // called after each event once windows are known; must not block
}

// Run streams events into out until ctx ends.
func (c *Collector) Run(ctx context.Context, out chan<- event.Event) {
	if c.UIDOf == nil {
		c.UIDOf = procfs.UID
	}
	if c.Now == nil {
		c.Now = time.Now
	}
	retry.Loop(ctx, c.Log, c.Compositor.Name()+" event stream", func(ctx context.Context) error { return c.session(ctx, out) })
}

func (c *Collector) session(ctx context.Context, out chan<- event.Event) error {
	s, err := c.Compositor.Events(ctx)
	if err != nil {
		return err
	}
	defer s.Close()
	go func() { <-ctx.Done(); s.Close() }()

	updates := make(chan Update)
	errc := make(chan error, 1)
	go func() {
		for {
			u, err := s.Next()
			if err != nil {
				errc <- err
				return
			}
			select {
			case updates <- u:
			case <-ctx.Done():
				return
			}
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
		case u := <-updates:
			changes, err := u(tr)
			if err != nil {
				c.Log.Debug("skipping compositor event", "err", err)
				continue
			}
			for _, ch := range changes {
				out <- c.lifecycleEvent(ch)
			}
			if !tr.Ready() {
				continue
			}
			if c.OnState != nil {
				c.OnState(tr)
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

// Source names the events a Collector records; older stores also hold "niri" ones.
const Source = "wm"

func (c *Collector) focusEvent(f *Focus) event.Event {
	e := event.Event{TS: c.Now(), Source: Source, UID: event.UnknownUID}
	if f == nil || f.Empty {
		e.Kind = "unfocus"
		e.Data = map[string]any{}
		if f != nil && f.WorkspaceName != "" {
			e.Data["workspace_name"] = f.WorkspaceName
		}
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
	e := event.Event{TS: c.Now(), Source: Source, UID: event.UnknownUID, Data: map[string]any{"window_id": w.ID}}
	if ch.Kind == Closed {
		e.Kind = "window_close"
		return e
	}
	e.Kind = "window_open"
	e.Data["app_id"] = w.AppID
	e.Data["title"] = w.Title
	if w.PID != 0 {
		e.Data["pid"] = w.PID
		e.UID = c.UIDOf(w.PID)
	}
	if w.WorkspaceID != 0 {
		e.Data["workspace_id"] = w.WorkspaceID
	}
	return e
}
