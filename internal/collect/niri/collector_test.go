package niri

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"slices"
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

func TestCollectorNamesTheEmptyWorkspaceOnUnfocus(t *testing.T) {
	sock := fakeNiri(t,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":null,"is_focused":true},{"id":2,"idx":2,"name":"OPS-12"},{"id":3,"idx":3,"name":"OPS-13"}]}}`,
		`{"WindowsChanged":{"windows":[{"id":3,"title":"vim","app_id":"foot","pid":77,"workspace_id":1,"is_focused":true}]}}`,
		`{"WorkspaceActivated":{"id":2,"focused":true}}`,
		`{"WindowFocusChanged":{"id":null}}`,
		`{"WorkspaceActivated":{"id":3,"focused":true}}`,
	)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan event.Event, 10)
	c := &Collector{Socket: sock, Debounce: time.Second, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		UIDOf: func(pid int) int { return pid }}
	go c.Run(ctx, out)
	var got []string
	for len(got) < 4 {
		select {
		case e := <-out:
			got = append(got, fmt.Sprint(e.Kind, " ", e.Data["workspace_name"]))
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out after %v", got)
		}
	}
	if want := []string{"window_open <nil>", "focus ", "unfocus OPS-12", "unfocus OPS-13"}; !slices.Equal(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestCollectorReportsStateAfterEachChange(t *testing.T) {
	sock := fakeNiri(t,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":"OPS-1"}]}}`,
		`{"WindowsChanged":{"windows":[{"id":3,"workspace_id":1}]}}`,
		`{"WindowClosed":{"id":3}}`,
	)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	counts := make(chan int, 10)
	c := &Collector{Socket: sock, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), UIDOf: func(int) int { return 0 },
		OnState: func(tr *Tracker) { counts <- tr.WindowsOn(1) }}
	go c.Run(ctx, make(chan event.Event, 10))
	for _, want := range []int{1, 0} {
		select {
		case got := <-counts:
			if got != want {
				t.Fatalf("windows on OPS-1: got %d want %d", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out")
		}
	}
}
