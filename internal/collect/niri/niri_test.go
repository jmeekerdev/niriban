package niri

import (
	"bufio"
	"os"
	"testing"
	"time"
)

func apply(t *testing.T, tr *Tracker, lines ...string) []Change {
	t.Helper()
	var all []Change
	for _, l := range lines {
		ch, err := tr.Apply([]byte(l))
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, ch...)
	}
	return all
}

func TestTrackerReplaysRecordedStream(t *testing.T) {
	f, err := os.Open("testdata/stream_initial.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tr := NewTracker()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if _, err := tr.Apply(sc.Bytes()); err != nil {
			t.Fatal(err)
		}
	}
	foc := tr.Focused()
	if foc == nil || foc.WindowID != 14 || foc.AppID != "Alacritty" || foc.WorkspaceIdx != 1 || foc.Output != "eDP-1" {
		t.Fatalf("focus: %+v", foc)
	}
}

func TestTrackerLifecycleAndFocus(t *testing.T) {
	tr := NewTracker()
	ch := apply(t, tr,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":"PROJ-1 · fix","output":"eDP-1"},{"id":2,"idx":2,"name":null}]}}`,
		`{"WindowsChanged":{"windows":[{"id":5,"title":"a","app_id":"foot","pid":10,"workspace_id":1,"is_focused":true}]}}`,
	)
	if len(ch) != 1 || ch[0].Kind != Opened {
		t.Fatalf("initial changes: %+v", ch)
	}
	if f := tr.Focused(); f.WorkspaceName != "PROJ-1 · fix" || f.PID != 10 {
		t.Fatalf("focus: %+v", f)
	}

	ch = apply(t, tr, `{"WindowOpenedOrChanged":{"window":{"id":6,"title":"b","app_id":"brave","workspace_id":2,"is_focused":true}}}`)
	if len(ch) != 1 || tr.Focused().WindowID != 6 {
		t.Fatalf("open: %+v focus %+v", ch, tr.Focused())
	}
	if ch = apply(t, tr, `{"WindowOpenedOrChanged":{"window":{"id":6,"title":"c","app_id":"brave","workspace_id":2,"is_focused":true}}}`); len(ch) != 0 {
		t.Fatalf("title change reported as lifecycle: %+v", ch)
	}

	apply(t, tr, `{"WindowFocusChanged":{"id":5}}`)
	if tr.Focused().WindowID != 5 {
		t.Fatal("focus change ignored")
	}
	ch = apply(t, tr, `{"WindowClosed":{"id":5}}`)
	if len(ch) != 1 || ch[0].Kind != Closed || tr.Focused() != nil {
		t.Fatalf("close: %+v focus %+v", ch, tr.Focused())
	}
	apply(t, tr, `{"WindowFocusChanged":{"id":null}}`, `{"KeyboardLayoutsChanged":{}}`)
	if tr.Focused() != nil {
		t.Fatal("null focus not applied")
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

func TestTrackerCountsWindowsPerWorkspace(t *testing.T) {
	tr := NewTracker()
	apply(t, tr,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":"OPS-1"},{"id":2,"idx":2,"name":null}]}}`,
		`{"WindowsChanged":{"windows":[{"id":10,"workspace_id":1},{"id":11,"workspace_id":1}]}}`,
		`{"WindowOpenedOrChanged":{"window":{"id":11,"workspace_id":2}}}`,
		`{"WindowClosed":{"id":10}}`,
	)
	if tr.WindowsOn(1) != 0 || tr.WindowsOn(2) != 1 {
		t.Fatalf("counts %d %d", tr.WindowsOn(1), tr.WindowsOn(2))
	}
	if ws := tr.Workspaces(); len(ws) != 2 || ws[0].ID != 1 || *ws[0].Name != "OPS-1" {
		t.Fatalf("workspaces %+v", ws)
	}
}

func TestTrackerKnowsTheFocusedEmptyWorkspace(t *testing.T) {
	tr := NewTracker()
	apply(t, tr,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":null,"output":"eDP-1","is_focused":true},{"id":2,"idx":2,"name":"OPS-12","output":"eDP-1"}]}}`,
		`{"WindowsChanged":{"windows":[{"id":5,"title":"a","app_id":"foot","workspace_id":1,"is_focused":true}]}}`,
		`{"WorkspaceActivated":{"id":2,"focused":true}}`,
		`{"WindowFocusChanged":{"id":null}}`,
	)
	f := tr.Focused()
	if f == nil || !f.Empty || f.WorkspaceID != 2 || f.WorkspaceName != "OPS-12" || f.Output != "eDP-1" {
		t.Fatalf("empty workspace focus: %+v", f)
	}
	apply(t, tr, `{"WorkspaceActivated":{"id":1,"focused":true}}`, `{"WindowFocusChanged":{"id":5}}`)
	if f := tr.Focused(); f.Empty || f.WindowID != 5 {
		t.Fatalf("back on a window: %+v", f)
	}
}

func TestTrackerKeepsFocusWhileAPanelHasTheKeyboard(t *testing.T) {
	tr := NewTracker()
	apply(t, tr,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":null,"is_focused":true},{"id":2,"idx":2,"name":null}]}}`,
		`{"WindowsChanged":{"windows":[{"id":5,"title":"a","app_id":"foot","workspace_id":1,"is_focused":true}]}}`,
		`{"WindowFocusChanged":{"id":null}}`,
	)
	if f := tr.Focused(); f == nil || f.Empty || f.WindowID != 5 {
		t.Fatalf("sidebar open: %+v", f)
	}
	apply(t, tr, `{"WindowsChanged":{"windows":[{"id":5,"title":"a","app_id":"foot","workspace_id":1}]}}`)
	if f := tr.Focused(); f == nil || f.WindowID != 5 {
		t.Fatalf("window list refreshed: %+v", f)
	}
	apply(t, tr, `{"WorkspaceActivated":{"id":2,"focused":true}}`)
	if f := tr.Focused(); f == nil || !f.Empty || f.WorkspaceID != 2 {
		t.Fatalf("moved to an empty workspace: %+v", f)
	}
	apply(t, tr, `{"WorkspaceActivated":{"id":1,"focused":true}}`, `{"WindowClosed":{"id":5}}`)
	if f := tr.Focused(); f == nil || !f.Empty {
		t.Fatalf("held window closed: %+v", f)
	}
}
