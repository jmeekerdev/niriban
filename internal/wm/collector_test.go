package wm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

// fakeStream hands out its updates, then blocks until closed.
type fakeStream struct {
	updates []Update
	closed  chan struct{}
}

func (s *fakeStream) Next() (Update, error) {
	if len(s.updates) > 0 {
		u := s.updates[0]
		s.updates = s.updates[1:]
		return u, nil
	}
	<-s.closed
	return nil, errors.New("closed")
}

func (s *fakeStream) Close() error {
	select {
	case <-s.closed:
	default:
		close(s.closed)
	}
	return nil
}

type fakeCompositor struct {
	Control
	updates []Update
}

func (f *fakeCompositor) Name() string                            { return "fake" }
func (f *fakeCompositor) Version(context.Context) (string, error) { return "1", nil }
func (f *fakeCompositor) Events(context.Context) (Stream, error) {
	return &fakeStream{updates: f.updates, closed: make(chan struct{})}, nil
}

func workspaces(ws ...Workspace) Update {
	return func(t *Tracker) ([]Change, error) { t.SetWorkspaces(ws); return nil, nil }
}
func windows(ws ...Window) Update {
	return func(t *Tracker) ([]Change, error) { return t.SetWindows(ws), nil }
}
func focus(id *uint64) Update {
	return func(t *Tracker) ([]Change, error) { t.SetFocus(id); return nil, nil }
}
func focusWorkspace(id uint64) Update {
	return func(t *Tracker) ([]Change, error) { t.FocusWorkspace(id); return nil, nil }
}
func remove(id uint64) Update {
	return func(t *Tracker) ([]Change, error) { return t.Remove(id), nil }
}

func run(t *testing.T, c *Collector, updates ...Update) <-chan event.Event {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	out := make(chan event.Event, 10)
	c.Compositor = &fakeCompositor{updates: updates}
	c.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	go c.Run(ctx, out)
	return out
}

func TestCollectorEmitsLifecycleAndFocus(t *testing.T) {
	out := run(t, &Collector{Debounce: time.Second, UIDOf: func(pid int) int { return 1000 + pid }},
		workspaces(Workspace{ID: 1, Idx: 1, Name: "PROJ-7", Output: "eDP-1"}),
		windows(Window{ID: 3, Title: "vim", AppID: "foot", PID: 77, WorkspaceID: 1, Focused: true}),
		remove(3),
	)
	want := []string{"window_open", "focus", "window_close", "unfocus"}
	for i, kind := range want {
		select {
		case e := <-out:
			if e.Kind != kind || e.Source != "wm" {
				t.Fatalf("event %d: got %s.%s want wm.%s (%+v)", i, e.Source, e.Kind, kind, e)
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
	out := run(t, &Collector{Debounce: time.Second, UIDOf: func(pid int) int { return pid }},
		workspaces(Workspace{ID: 1, Idx: 1, Focused: true}, Workspace{ID: 2, Idx: 2, Name: "OPS-12"}, Workspace{ID: 3, Idx: 3, Name: "OPS-13"}),
		windows(Window{ID: 3, Title: "vim", AppID: "foot", PID: 77, WorkspaceID: 1, Focused: true}),
		focusWorkspace(2),
		focus(nil),
		focusWorkspace(3),
	)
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
	counts := make(chan int, 10)
	run(t, &Collector{UIDOf: func(int) int { return 0 }, OnState: func(tr *Tracker) { counts <- tr.WindowsOn(1) }},
		workspaces(Workspace{ID: 1, Idx: 1, Name: "OPS-1"}),
		windows(Window{ID: 3, WorkspaceID: 1}),
		remove(3),
	)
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

func TestDebouncer(t *testing.T) {
	d := &Debouncer{Delay: 5 * time.Second}
	t0 := time.Unix(1000, 0)
	win := func(id uint64, title string) *Focus { return &Focus{WindowID: id, Title: title, WorkspaceID: 1} }

	if _, ok := d.Observe(win(1, "a"), t0); !ok {
		t.Fatal("first focus not emitted")
	}
	if _, ok := d.Observe(win(1, "◐ a"), t0.Add(time.Second)); ok {
		t.Fatal("spinner-only change emitted")
	}
	if _, ok := d.Observe(win(1, "b"), t0.Add(time.Second)); ok {
		t.Fatal("title change inside window emitted immediately")
	}
	if dl, ok := d.Deadline(); !ok || !dl.Equal(t0.Add(5*time.Second)) {
		t.Fatalf("deadline %v %v", dl, ok)
	}
	if _, ok := d.Tick(t0.Add(4 * time.Second)); ok {
		t.Fatal("flushed early")
	}
	if f, ok := d.Tick(t0.Add(5 * time.Second)); !ok || f.Title != "b" {
		t.Fatalf("flush: %+v %v", f, ok)
	}
	if _, ok := d.Observe(win(2, "x"), t0.Add(6*time.Second)); !ok {
		t.Fatal("window switch not immediate")
	}
	if f, ok := d.Observe(nil, t0.Add(6*time.Second)); !ok || f != nil {
		t.Fatal("unfocus not immediate")
	}
	if _, ok := d.Observe(nil, t0.Add(7*time.Second)); ok {
		t.Fatal("repeated nil emitted")
	}
}

func TestTrackerKeepsFocusWhileAPanelHasTheKeyboard(t *testing.T) {
	tr := NewTracker()
	tr.SetWorkspaces([]Workspace{{ID: 1, Idx: 1, Focused: true}, {ID: 2, Idx: 2}})
	tr.SetWindows([]Window{{ID: 5, Title: "a", AppID: "foot", WorkspaceID: 1, Focused: true}})
	tr.SetFocus(nil)
	if f := tr.Focused(); f == nil || f.Empty || f.WindowID != 5 {
		t.Fatalf("sidebar open: %+v", f)
	}
	tr.SetWindows([]Window{{ID: 5, Title: "a", AppID: "foot", WorkspaceID: 1}})
	if f := tr.Focused(); f == nil || f.WindowID != 5 {
		t.Fatalf("window list refreshed: %+v", f)
	}
	tr.FocusWorkspace(2)
	if f := tr.Focused(); f == nil || !f.Empty || f.WorkspaceID != 2 {
		t.Fatalf("moved to an empty workspace: %+v", f)
	}
	tr.FocusWorkspace(1)
	tr.Remove(5)
	if f := tr.Focused(); f == nil || !f.Empty {
		t.Fatalf("held window closed: %+v", f)
	}
}
