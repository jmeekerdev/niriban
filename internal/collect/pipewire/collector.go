package pipewire

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/retry"
)

// Collector runs `pw-dump --monitor` and reports apps starting or stopping capture, restarting it on exit.
type Collector struct {
	Command []string // e.g. ["pw-dump", "--monitor", "--no-colors"]; empty disables
	Log     *slog.Logger
}

// Run streams capture events into out until ctx ends.
func (c *Collector) Run(ctx context.Context, out chan<- event.Event) {
	if len(c.Command) == 0 {
		c.Log.Info("pipewire capture detection disabled (pipewire_command is empty)")
		return
	}
	if _, err := exec.LookPath(c.Command[0]); err != nil {
		c.Log.Warn("pipewire capture detection unavailable", "err", err)
		return
	}
	var t Tracker // kept across restarts so a stream that vanished meanwhile is reported as stopped
	retry.Loop(ctx, c.Log, "pipewire monitor", func(ctx context.Context) error { return c.session(ctx, &t, out) })
}

func (c *Collector) session(ctx context.Context, t *Tracker, out chan<- event.Event) error {
	cmd := exec.CommandContext(ctx, c.Command[0], c.Command[1:]...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	dec := json.NewDecoder(stdout)
	for full := true; ; full = false {
		var objs []object
		if err := dec.Decode(&objs); err != nil {
			break
		}
		for _, ch := range t.Apply(objs, full) {
			e := event.Event{TS: time.Now(), Source: "pipewire", Kind: "capture", UID: os.Getuid(),
				Data: map[string]any{"app": ch.App, "capturing": ch.Capturing}}
			select {
			case out <- e:
			case <-ctx.Done():
			}
		}
	}
	return errors.Join(errors.New("pw-dump exited"), cmd.Wait())
}
