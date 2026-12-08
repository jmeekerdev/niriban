package niri

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

// fakeNiri answers EventStream with the given lines, then holds the connection open.
func fakeNiri(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "niri.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		r := bufio.NewReader(conn)
		if req, _ := r.ReadString('\n'); req != "\"EventStream\"\n" {
			conn.Close()
			return
		}
		io.WriteString(conn, `{"Ok":"Handled"}`+"\n")
		for _, l := range lines {
			io.WriteString(conn, l+"\n")
		}
	}()
	return path
}

func TestCollectorEmitsLifecycleAndFocus(t *testing.T) {
	sock := fakeNiri(t,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":"PROJ-7","output":"eDP-1"}]}}`,
		`{"WindowsChanged":{"windows":[{"id":3,"title":"vim","app_id":"foot","pid":77,"workspace_id":1,"is_focused":true}]}}`,
		`{"WindowFocusChanged":{"id":null}}`,
	)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan event.Event, 10)
	c := &Collector{Socket: sock, Debounce: time.Second, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		UIDOf: func(pid int) int { return 1000 + pid }}
	go c.Run(ctx, out)

	want := []string{"window_open", "focus", "unfocus"}
	for i, kind := range want {
		select {
		case e := <-out:
			if e.Kind != kind {
				t.Fatalf("event %d: got %s want %s (%+v)", i, e.Kind, kind, e)
			}
			if kind == "focus" && (e.UID != 1077 || e.Data["workspace_name"] != "PROJ-7") {
				t.Fatalf("focus event: %+v", e)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for %s", kind)
		}
	}
}
