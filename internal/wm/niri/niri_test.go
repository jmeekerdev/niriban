package niri

import (
	"bufio"
	"os"
	"testing"

	"github.com/jmeekerdev/niriban/internal/wm"
)

func apply(t *testing.T, tr *wm.Tracker, lines ...string) []wm.Change {
	t.Helper()
	var all []wm.Change
	for _, l := range lines {
		ch, err := Apply(tr, []byte(l))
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
	tr := wm.NewTracker()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if _, err := Apply(tr, sc.Bytes()); err != nil {
			t.Fatal(err)
		}
	}
	foc := tr.Focused()
	if foc == nil || foc.WindowID != 14 || foc.AppID != "Alacritty" || foc.WorkspaceIdx != 1 || foc.Output != "eDP-1" {
		t.Fatalf("focus: %+v", foc)
	}
}

func TestTrackerLifecycleAndFocus(t *testing.T) {
	tr := wm.NewTracker()
	ch := apply(t, tr,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":"PROJ-1 · fix","output":"eDP-1"},{"id":2,"idx":2,"name":null}]}}`,
		`{"WindowsChanged":{"windows":[{"id":5,"title":"a","app_id":"foot","pid":10,"workspace_id":1,"is_focused":true}]}}`,
	)
	if len(ch) != 1 || ch[0].Kind != wm.Opened {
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
	if len(ch) != 1 || ch[0].Kind != wm.Closed || tr.Focused() != nil {
		t.Fatalf("close: %+v focus %+v", ch, tr.Focused())
	}
	apply(t, tr, `{"WindowFocusChanged":{"id":null}}`, `{"KeyboardLayoutsChanged":{}}`)
	if tr.Focused() != nil {
		t.Fatal("null focus not applied")
	}
}

func TestTrackerCountsWindowsPerWorkspace(t *testing.T) {
	tr := wm.NewTracker()
	apply(t, tr,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":"OPS-1"},{"id":2,"idx":2,"name":null}]}}`,
		`{"WindowsChanged":{"windows":[{"id":10,"workspace_id":1},{"id":11,"workspace_id":1}]}}`,
		`{"WindowOpenedOrChanged":{"window":{"id":11,"workspace_id":2}}}`,
		`{"WindowClosed":{"id":10}}`,
	)
	if tr.WindowsOn(1) != 0 || tr.WindowsOn(2) != 1 {
		t.Fatalf("counts %d %d", tr.WindowsOn(1), tr.WindowsOn(2))
	}
	if ws := tr.Workspaces(); len(ws) != 2 || ws[0].ID != 1 || ws[0].Name != "OPS-1" {
		t.Fatalf("workspaces %+v", ws)
	}
}

func TestTrackerKnowsTheFocusedEmptyWorkspace(t *testing.T) {
	tr := wm.NewTracker()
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
