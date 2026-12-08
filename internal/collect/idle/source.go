// Package idle detects when the user stops using keyboard and mouse.
// The preferred source is ext_idle_notifier_v1 v2 "input idle", which ignores idle inhibitors.
package idle

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/retry"
)

// Idle source modes accepted in config.
const (
	ModeAuto     = "auto"     // Wayland input idle, else swayidle
	ModeWayland  = "wayland"  // Wayland input idle only
	ModeSwayidle = "swayidle" // swayidle only
	ModeNone     = "none"
)

// Modes lists the valid idle_source values.
var Modes = []string{ModeAuto, ModeWayland, ModeSwayidle, ModeNone}

// Source runs the configured idle detector.
type Source struct {
	Mode     string
	Socket   string // Wayland compositor socket
	Timeout  time.Duration
	Swayidle *Runner
	Log      *slog.Logger
}

// Run detects idle until ctx ends. Wayland events go to out; swayidle reports through `niriban emit`.
func (s *Source) Run(ctx context.Context, out chan<- event.Event) {
	switch s.Mode {
	case ModeNone:
		s.Log.Info("idle detection disabled (idle_source = none)")
	case ModeSwayidle:
		s.Swayidle.Run(ctx)
	case ModeWayland, ModeAuto:
		err := s.runWayland(ctx, out)
		if !errors.Is(err, ErrUnsupported) {
			return
		}
		if s.Mode == ModeWayland {
			s.Log.Error("idle detection unavailable", "err", err)
			return
		}
		s.Log.Warn("falling back to swayidle (idle inhibitors will hide away time)", "err", err)
		s.Swayidle.Run(ctx)
	}
}

func (s *Source) runWayland(ctx context.Context, out chan<- event.Event) error {
	since := int(s.Timeout.Seconds())
	return retry.Loop(ctx, s.Log, "wayland idle watcher", func(ctx context.Context) error {
		idle := false
		err := Watch(ctx, s.Socket, s.Timeout, func(now bool) {
			idle = now
			out <- idleEvent(now, since)
		})
		if idle {
			out <- idleEvent(false, 0) // don't leave an open idle span across a reconnect
		}
		if errors.Is(err, ErrUnsupported) {
			return retry.Permanent(err)
		}
		return err
	})
}

func idleEvent(idle bool, sinceSec int) event.Event {
	e := event.Event{TS: time.Now(), Source: "idle", Kind: "end", UID: os.Getuid(), Data: map[string]any{}}
	if idle {
		e.Kind = "start"
		e.Data["since_sec"] = sinceSec
	}
	return e
}
