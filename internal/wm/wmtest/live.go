//go:build live

// Package wmtest drives a real compositor through niriban's backend; scripts/wm-live-test.sh runs it.
package wmtest

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/ticketws"
	"github.com/jmeekerdev/niriban/internal/wm"
)

// Live opens a ticket workspace with a real terminal, checks the recorded focus, reopens, releases,
// then calls leave (which must move to another, empty workspace) and expects an unfocus.
func Live(t *testing.T, c wm.Compositor, leave func() error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if v, err := c.Version(ctx); err != nil || v == "" {
		t.Fatalf("version %q %v", v, err)
	}
	out := make(chan event.Event, 100)
	col := &wm.Collector{Compositor: c, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), UIDOf: func(int) int { return os.Getuid() }}
	go col.Run(ctx, out)

	launch := [][]string{{"foot", "-T", "ticket's terminal"}}
	key := ticketws.LaunchKey(0, launch[0])
	got, err := ticketws.Open(c, "OPS-77", launch, nil)
	if err != nil || got[key] == 0 {
		t.Fatalf("open: %v %v", got, err)
	}
	waitFor(t, out, func(e event.Event) bool {
		pid, _ := e.Data["pid"].(int)
		return e.Kind == "focus" && e.Data["workspace_name"] == "OPS-77" && e.Data["app_id"] == "foot" &&
			e.Data["title"] == "ticket's terminal" && pid > 0
	})
	again, err := ticketws.Open(c, "OPS-77", launch, got)
	if err != nil || again[key] != got[key] {
		t.Fatalf("reopen relaunched: %v %v", again, err)
	}
	if err := ticketws.Close(c, "OPS-77"); err != nil {
		t.Fatal(err)
	}
	ws, err := c.Workspaces()
	for _, w := range ws {
		if w.Name == "OPS-77" {
			t.Fatalf("still named: %+v %v", ws, err)
		}
	}
	if err := leave(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, out, func(e event.Event) bool { return e.Kind == "unfocus" })
}

func waitFor(t *testing.T, out <-chan event.Event, ok func(event.Event) bool) {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case e := <-out:
			t.Logf("%s %v", e.Kind, e.Data)
			if ok(e) {
				return
			}
		case <-deadline:
			t.Fatal("timed out")
		}
	}
}
