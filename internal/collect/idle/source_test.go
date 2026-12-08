package idle

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestSourceEmitsWaylandIdleEvents(t *testing.T) {
	sock, _ := startFake(t, 2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan event.Event, 4)
	s := &Source{Mode: ModeAuto, Socket: sock, Timeout: 2 * time.Minute, Log: quiet}
	go s.Run(ctx, out)

	start, end := <-out, <-out
	if start.Kind != "start" || start.Data["since_sec"] != 120 || end.Kind != "end" || start.Source != "idle" {
		t.Fatalf("events: %+v %+v", start, end)
	}
}

func TestSourceAutoFallsBackWhenUnsupported(t *testing.T) {
	sock, _ := startFake(t, 1)
	s := &Source{Mode: ModeAuto, Socket: sock, Timeout: time.Minute, Log: quiet,
		Swayidle: &Runner{Command: nil, Log: quiet}} // fallback runs and returns at once
	done := make(chan struct{})
	go func() { s.Run(context.Background(), make(chan event.Event, 1)); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("auto mode did not fall back")
	}
}
