package niri_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jmeekerdev/niriban/internal/ticketws"
	"github.com/jmeekerdev/niriban/internal/wm/niri"
)

const two = `[{"id":1,"idx":1,"name":null,"output":"eDP-1","is_focused":true,"active_window_id":8},
 {"id":3,"idx":2,"name":null,"output":"eDP-1","is_focused":false,"active_window_id":null},
 {"id":5,"idx":1,"name":null,"output":"HDMI-A-1","is_focused":false,"active_window_id":null}]`

// fakeNiri answers Workspaces with ws and Windows with one window per spawned command, placed on
// workspace id 3, and records every action as JSON.
func fakeNiri(ws string, calls *[]string) *niri.Niri {
	windows := 0
	return niri.WithRequester(func(req, out any) error {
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
		if strings.Contains(string(b), "Spawn") {
			windows++
		}
		return nil
	})
}

func TestOpenNamesTheEmptyWorkspaceAndOpensTheTicket(t *testing.T) {
	var calls []string
	got, err := ticketws.Open(fakeNiri(two, &calls), "OPS-12", [][]string{{"brave", "--new-window", "https://x/browse/OPS-12"}, {"foot", "-D", "/w/OPS-12"}}, nil)
	if err != nil {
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
	if len(got) != 2 {
		t.Fatalf("launched %v", got)
	}
}

func TestOpenFocusesAnExistingTicketWorkspace(t *testing.T) {
	var calls []string
	ws := `[{"id":1,"idx":1,"name":"OPS-12","output":"eDP-1","is_focused":false,"active_window_id":8},
	 {"id":3,"idx":2,"name":null,"output":"eDP-1","is_focused":true,"active_window_id":null}]`
	if _, err := ticketws.Open(fakeNiri(ws, &calls), "OPS-12", [][]string{{"xdg-open", "u"}}, nil); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{`{"Action":{"FocusWorkspace":{"reference":{"Name":"OPS-12"}}}}`}) {
		t.Fatalf("calls %q", calls)
	}
}

func TestOpenNeedsAnEmptyWorkspaceOnTheFocusedOutput(t *testing.T) {
	var calls []string
	ws := `[{"id":1,"idx":1,"name":null,"output":"eDP-1","is_focused":true,"active_window_id":8},
	 {"id":5,"idx":1,"name":null,"output":"HDMI-A-1","is_focused":false,"active_window_id":null}]`
	if _, err := ticketws.Open(fakeNiri(ws, &calls), "OPS-12", nil, nil); err == nil || len(calls) != 0 {
		t.Fatalf("err %v calls %q", err, calls)
	}
}

func TestOpenReportsNiriFailure(t *testing.T) {
	n := niri.WithRequester(func(req, out any) error { return errors.New("niri not running") })
	if _, err := ticketws.Open(n, "OPS-12", nil, nil); err == nil || !strings.Contains(err.Error(), "niri not running") {
		t.Fatalf("err %v", err)
	}
}

func TestCloseUnnamesTheWorkspace(t *testing.T) {
	var calls []string
	ws := `[{"id":1,"idx":1,"name":"OPS-12","output":"eDP-1","is_focused":true,"active_window_id":8}]`
	if err := ticketws.Close(fakeNiri(ws, &calls), "OPS-12"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{`{"Action":{"UnsetWorkspaceName":{"reference":{"Name":"OPS-12"}}}}`}) {
		t.Fatalf("calls %q", calls)
	}
}

func TestFromEnvNeedsNiriSession(t *testing.T) {
	t.Setenv("NIRI_SOCKET", "")
	if _, err := niri.FromEnv(); err == nil {
		t.Fatal("no error without NIRI_SOCKET")
	}
}
