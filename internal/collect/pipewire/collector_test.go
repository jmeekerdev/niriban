package pipewire

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

func TestCollectorTurnsMonitorOutputIntoCaptureEvents(t *testing.T) {
	script := `printf '%s\n' '[` + device + `,` + braveMic + `]' '[{"id":80,"info":null}]'; sleep 5`
	c := &Collector{Command: []string{"sh", "-c", script}, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	out := make(chan event.Event, 4)
	go c.Run(ctx, out)

	for _, want := range []bool{true, false} {
		select {
		case e := <-out:
			if e.Source != "pipewire" || e.Kind != "capture" || e.Data["app"] != "brave" || e.Data["capturing"] != want {
				t.Fatalf("got %+v, want brave capturing=%v", e, want)
			}
			if err := event.Validate(&e); err != nil {
				t.Fatalf("event fails the ingest schema: %v", err)
			}
		case <-ctx.Done():
			t.Fatal("timed out waiting for capture events")
		}
	}
}
