package niriws

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const two = `[{"id":1,"idx":1,"name":null,"output":"eDP-1","is_focused":true,"active_window_id":8},
 {"id":3,"idx":2,"name":null,"output":"eDP-1","is_focused":false,"active_window_id":null},
 {"id":5,"idx":1,"name":null,"output":"HDMI-A-1","is_focused":false,"active_window_id":null}]`

// fakeNiri answers "msg -j workspaces" with ws and records every other call.
func fakeNiri(ws string, calls *[]string) Runner {
	return func(args ...string) ([]byte, error) {
		cmd := strings.Join(args, " ")
		if cmd == "msg -j workspaces" {
			return []byte(ws), nil
		}
		*calls = append(*calls, cmd)
		return nil, nil
	}
}

func TestOpenNamesTheEmptyWorkspaceAndOpensTheTicket(t *testing.T) {
	var calls []string
	if err := Open(fakeNiri(two, &calls), "OPS-12", [][]string{{"brave", "--new-window", "https://x/browse/OPS-12"}, {"foot", "-D", "/w/OPS-12"}}); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"msg action set-workspace-name --workspace 2 OPS-12",
		"msg action focus-workspace OPS-12",
		"msg action spawn -- brave --new-window https://x/browse/OPS-12",
		"msg action spawn -- foot -D /w/OPS-12",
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
	if !reflect.DeepEqual(calls, []string{"msg action focus-workspace OPS-12"}) {
		t.Fatalf("calls %q", calls)
	}
}

func TestOpenReportsNiriFailure(t *testing.T) {
	r := func(args ...string) ([]byte, error) { return nil, errors.New("niri not running") }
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
	if !reflect.DeepEqual(calls, []string{"msg action unset-workspace-name --workspace OPS-12"}) {
		t.Fatalf("calls %q", calls)
	}
	if err := Close(fakeNiri(ws, &calls), "OPS-99"); err == nil {
		t.Fatal("closing a missing workspace succeeded")
	}
}
