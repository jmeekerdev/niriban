package niriws

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

const two = `[{"id":1,"idx":1,"name":null,"output":"eDP-1","is_focused":true,"active_window_id":8},
 {"id":3,"idx":2,"name":null,"output":"eDP-1","is_focused":false,"active_window_id":null},
 {"id":5,"idx":1,"name":null,"output":"HDMI-A-1","is_focused":false,"active_window_id":null}]`

// fakeNiri answers Workspaces with ws and Windows with one window per spawned command (except "never"),
// placed on workspace id 3, and records every action as JSON.
func fakeNiri(ws string, calls *[]string) Requester {
	windows := 0
	return func(req, out any) error {
		switch req {
		case "Workspaces":
			return json.Unmarshal([]byte(`{"Workspaces":`+ws+`}`), out)
		case "Windows":
			list := make([]map[string]any, windows)
			for i := range list {
				list[i] = map[string]any{"id": i + 100, "workspace_id": 3}
			}
			b, _ := json.Marshal(map[string]any{"Windows": list})
			return json.Unmarshal(b, out)
		}
		b, _ := json.Marshal(req)
		*calls = append(*calls, string(b))
		if strings.Contains(string(b), "Spawn") && !strings.Contains(string(b), "never") {
			windows++
		}
		return nil
	}
}

func init() { pollEvery = 0 }

func TestOpenNamesTheEmptyWorkspaceAndOpensTheTicket(t *testing.T) {
	var calls []string
	if _, err := Open(fakeNiri(two, &calls), "OPS-12", [][]string{{"brave", "--new-window", "https://x/browse/OPS-12"}, {"foot", "-D", "/w/OPS-12"}}, nil); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`{"Action":{"SetWorkspaceName":{"name":"OPS-12","workspace":{"Index":2}}}}`,
		`{"Action":{"FocusWorkspace":{"reference":{"Name":"OPS-12"}}}}`,
		`{"Action":{"Spawn":{"command":["brave","--new-window","https://x/browse/OPS-12"]}}}`,
		`{"Action":{"Spawn":{"command":["foot","-D","/w/OPS-12"]}}}`,
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls %q", calls)
	}
}

func TestOpenFocusesAnExistingTicketWorkspace(t *testing.T) {
	var calls []string
	ws := `[{"id":1,"idx":1,"name":"OPS-12","output":"eDP-1","is_focused":false,"active_window_id":8},
	 {"id":3,"idx":2,"name":null,"output":"eDP-1","is_focused":true,"active_window_id":null}]`
	if _, err := Open(fakeNiri(ws, &calls), "OPS-12", [][]string{{"xdg-open", "u"}}, nil); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{`{"Action":{"FocusWorkspace":{"reference":{"Name":"OPS-12"}}}}`}) {
		t.Fatalf("calls %q", calls)
	}
}

func TestOpenReportsNiriFailure(t *testing.T) {
	r := func(req, out any) error { return errors.New("niri not running") }
	if _, err := Open(r, "OPS-12", nil, nil); err == nil || !strings.Contains(err.Error(), "niri not running") {
		t.Fatalf("err %v", err)
	}
}

func TestCloseUnnamesTheWorkspace(t *testing.T) {
	var calls []string
	ws := `[{"id":1,"idx":1,"name":"OPS-12","output":"eDP-1","is_focused":true,"active_window_id":8}]`
	if err := Close(fakeNiri(ws, &calls), "OPS-12"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{`{"Action":{"UnsetWorkspaceName":{"reference":{"Name":"OPS-12"}}}}`}) {
		t.Fatalf("calls %q", calls)
	}
	if err := Close(fakeNiri(ws, &calls), "OPS-99"); err == nil {
		t.Fatal("closing a missing workspace succeeded")
	}
}

func TestSocketNeedsNiriSession(t *testing.T) {
	t.Setenv("NIRI_SOCKET", "")
	if _, err := Socket(); err == nil {
		t.Fatal("no error without NIRI_SOCKET")
	}
}

func TestOpenRelaunchesAnEmptyTicketWorkspace(t *testing.T) {
	var calls []string
	ws := `[{"id":1,"idx":1,"name":null,"output":"eDP-1","is_focused":true,"active_window_id":8},
	 {"id":3,"idx":2,"name":"OPS-12","output":"eDP-1","is_focused":false,"active_window_id":null}]`
	if _, err := Open(fakeNiri(ws, &calls), "OPS-12", [][]string{{"xdg-open", "u"}}, nil); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`{"Action":{"FocusWorkspace":{"reference":{"Name":"OPS-12"}}}}`,
		`{"Action":{"Spawn":{"command":["xdg-open","u"]}}}`,
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls %q", calls)
	}
}

// Each command's window must show up before the next starts, so they line up in launch order.
func TestOpenWaitsForEachWindowInTurn(t *testing.T) {
	var calls []string
	seen := []int{}
	base := fakeNiri(two, &calls)
	spy := func(req, out any) error {
		err := base(req, out)
		if req == "Windows" {
			seen = append(seen, len(calls))
		}
		return err
	}
	defer func(d time.Duration) { waitFor = d }(waitFor)
	waitFor = 50 * time.Millisecond
	if _, err := Open(spy, "OPS-12", [][]string{{"never"}, {"a"}, {"b"}}, nil); err != nil {
		t.Fatal(err)
	}
	// calls: name, focus, spawn never (times out), spawn a (seen), spawn b (seen)
	if len(calls) != 5 || seen[len(seen)-1] != 5 || !slices.Contains(seen, 4) {
		t.Fatalf("calls %q, window polls after call counts %v", calls, seen)
	}
	if slices.Contains(seen, 5) && slices.Index(seen, 5) < slices.Index(seen, 4) {
		t.Fatalf("spawned b before a's window appeared: %v", seen)
	}
}

// windowsNiri serves one named workspace (id 3) holding the given window ids; each spawn adds the next id.
func windowsNiri(ids []uint64, calls *[]string) Requester {
	next := uint64(200)
	return func(req, out any) error {
		switch req {
		case "Workspaces":
			return json.Unmarshal([]byte(`{"Workspaces":[{"id":3,"idx":2,"name":"OPS-12","output":"eDP-1","is_focused":true,"active_window_id":1}]}`), out)
		case "Windows":
			list := []map[string]any{{"id": 1, "workspace_id": 9}} // elsewhere
			for _, id := range ids {
				list = append(list, map[string]any{"id": id, "workspace_id": 3})
			}
			b, _ := json.Marshal(map[string]any{"Windows": list})
			return json.Unmarshal(b, out)
		}
		b, _ := json.Marshal(req)
		*calls = append(*calls, string(b))
		if strings.Contains(string(b), "Spawn") {
			ids = append(ids, next)
			next++
		}
		return nil
	}
}

func TestOpenRecordsEachLaunchedWindow(t *testing.T) {
	var calls []string
	defer func(d time.Duration) { waitFor = d }(waitFor)
	waitFor = 20 * time.Millisecond
	launch := [][]string{{"brave", "u"}, {"never"}, {"foot"}}
	got, err := Open(fakeNiri(two, &calls), "OPS-12", launch, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := Launched{LaunchKey(0, launch[0]): 100, LaunchKey(2, launch[2]): 101}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("launched %v, want %v", got, want)
	}
}

// Closing one of the ticket's windows and reopening brings back just that one.
func TestOpenRelaunchesOnlyClosedWindows(t *testing.T) {
	var calls []string
	launch := [][]string{{"brave", "u"}, {"foot"}, {"foot", "-ai"}, {"xdg-open", "u"}}
	had := Launched{LaunchKey(0, launch[0]): 50, LaunchKey(1, launch[1]): 51, LaunchKey(2, launch[2]): 52}
	got, err := Open(windowsNiri([]uint64{50, 52, 77}, &calls), "OPS-12", launch, had)
	if err != nil {
		t.Fatal(err)
	}
	wantCalls := []string{
		`{"Action":{"FocusWorkspace":{"reference":{"Name":"OPS-12"}}}}`,
		`{"Action":{"Spawn":{"command":["foot"]}}}`,
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("calls %q", calls)
	}
	want := Launched{LaunchKey(0, launch[0]): 50, LaunchKey(1, launch[1]): 200, LaunchKey(2, launch[2]): 52}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("launched %v, want %v", got, want)
	}
}

// Windows niriban did not record (an older version opened them, or the user did) are left alone.
func TestOpenWithoutRecordOnlyFocuses(t *testing.T) {
	var calls []string
	got, err := Open(windowsNiri([]uint64{77}, &calls), "OPS-12", [][]string{{"foot"}}, nil)
	if err != nil || len(got) != 0 || len(calls) != 1 {
		t.Fatalf("err %v, launched %v, calls %q", err, got, calls)
	}
}
