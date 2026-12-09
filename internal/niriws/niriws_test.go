package niriws

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

const two = `[{"id":1,"idx":1,"name":null,"output":"eDP-1","is_focused":true,"active_window_id":8},
 {"id":3,"idx":2,"name":null,"output":"eDP-1","is_focused":false,"active_window_id":null},
 {"id":5,"idx":1,"name":null,"output":"HDMI-A-1","is_focused":false,"active_window_id":null}]`

// fakeNiri answers the Workspaces request with ws and records every other request as JSON.
func fakeNiri(ws string, calls *[]string) Requester {
	return func(req, out any) error {
		if req == "Workspaces" {
			return json.Unmarshal([]byte(`{"Workspaces":`+ws+`}`), out)
		}
		b, _ := json.Marshal(req)
		*calls = append(*calls, string(b))
		return nil
	}
}

func TestOpenNamesTheEmptyWorkspaceAndOpensTheTicket(t *testing.T) {
	var calls []string
	if err := Open(fakeNiri(two, &calls), "OPS-12", [][]string{{"brave", "--new-window", "https://x/browse/OPS-12"}, {"foot", "-D", "/w/OPS-12"}}); err != nil {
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
	if err := Open(fakeNiri(ws, &calls), "OPS-12", [][]string{{"xdg-open", "u"}}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{`{"Action":{"FocusWorkspace":{"reference":{"Name":"OPS-12"}}}}`}) {
		t.Fatalf("calls %q", calls)
	}
}

func TestOpenReportsNiriFailure(t *testing.T) {
	r := func(req, out any) error { return errors.New("niri not running") }
	if err := Open(r, "OPS-12", nil); err == nil || !strings.Contains(err.Error(), "niri not running") {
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
	if err := Open(fakeNiri(ws, &calls), "OPS-12", [][]string{{"xdg-open", "u"}}); err != nil {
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
