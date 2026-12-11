package ticketws

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/wm"
)

// fakeControl keeps workspaces and the windows on each; a spawn opens a window unless argv[0] is "never".
type fakeControl struct {
	ws    []wm.Workspace
	on    map[uint64][]uint64
	next  uint64
	calls []string
	err   error
}

func (f *fakeControl) Workspaces() ([]wm.Workspace, error) { return slices.Clone(f.ws), f.err }
func (f *fakeControl) WindowsOn(w wm.Workspace) ([]uint64, error) {
	f.calls = append(f.calls, "list")
	return slices.Clone(f.on[w.ID]), nil
}
func (f *fakeControl) Claim(key string, _ []wm.Workspace) (wm.Workspace, error) {
	f.calls = append(f.calls, "claim "+key)
	w := wm.Workspace{ID: 99, Name: key}
	f.ws = append(f.ws, w)
	return w, nil
}
func (f *fakeControl) Focus(key string) error { f.calls = append(f.calls, "focus "+key); return nil }
func (f *fakeControl) Spawn(w wm.Workspace, argv []string) error {
	f.calls = append(f.calls, "spawn "+strings.Join(argv, " "))
	if argv[0] != "never" {
		f.next++
		f.on[w.ID] = append(f.on[w.ID], 200+f.next)
	}
	return nil
}
func (f *fakeControl) Release(key string) error {
	f.calls = append(f.calls, "release "+key)
	return nil
}
func (f *fakeControl) KeepsEmptyNamed() bool { return true }

func spawns(calls []string) []string {
	return slices.DeleteFunc(slices.Clone(calls), func(c string) bool { return c == "list" })
}

func init() { pollEvery = 0 }

func TestOpenClaimsAWorkspaceAndLaunchesInOrder(t *testing.T) {
	f := &fakeControl{on: map[uint64][]uint64{}}
	defer func(d time.Duration) { waitFor = d }(waitFor)
	waitFor = 20 * time.Millisecond
	launch := [][]string{{"brave", "u"}, {"never"}, {"foot"}}
	got, err := Open(f, "OPS-12", launch, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"claim OPS-12", "focus OPS-12", "spawn brave u", "spawn never", "spawn foot"}; !slices.Equal(spawns(f.calls), want) {
		t.Fatalf("calls %q", f.calls)
	}
	if want := (Launched{LaunchKey(0, launch[0]): 201, LaunchKey(2, launch[2]): 202}); !reflect.DeepEqual(got, want) {
		t.Fatalf("launched %v, want %v", got, want)
	}
}

// Each command's window must show up before the next starts, so they line up in launch order.
func TestOpenWaitsForEachWindowInTurn(t *testing.T) {
	f := &fakeControl{on: map[uint64][]uint64{}}
	if _, err := Open(f, "OPS-12", [][]string{{"a"}, {"b"}}, nil); err != nil {
		t.Fatal(err)
	}
	a, b := slices.Index(f.calls, "spawn a"), slices.Index(f.calls, "spawn b")
	if a < 0 || b < 0 || !slices.Contains(f.calls[a+1:b], "list") {
		t.Fatalf("spawned b before polling for a's window: %q", f.calls)
	}
}

func TestOpenRelaunchesAnEmptyTicketWorkspace(t *testing.T) {
	f := &fakeControl{ws: []wm.Workspace{{ID: 3, Name: "OPS-12"}}, on: map[uint64][]uint64{}}
	if _, err := Open(f, "OPS-12", [][]string{{"xdg-open", "u"}}, nil); err != nil {
		t.Fatal(err)
	}
	if want := []string{"focus OPS-12", "spawn xdg-open u"}; !slices.Equal(spawns(f.calls), want) {
		t.Fatalf("calls %q", f.calls)
	}
}

// Closing one of the ticket's windows and reopening brings back just that one.
func TestOpenRelaunchesOnlyClosedWindows(t *testing.T) {
	f := &fakeControl{ws: []wm.Workspace{{ID: 3, Name: "OPS-12"}}, on: map[uint64][]uint64{3: {50, 52, 77}}}
	launch := [][]string{{"brave", "u"}, {"foot"}, {"foot", "-ai"}, {"xdg-open", "u"}}
	had := Launched{LaunchKey(0, launch[0]): 50, LaunchKey(1, launch[1]): 51, LaunchKey(2, launch[2]): 52}
	got, err := Open(f, "OPS-12", launch, had)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"focus OPS-12", "spawn foot"}; !slices.Equal(spawns(f.calls), want) {
		t.Fatalf("calls %q", f.calls)
	}
	want := Launched{LaunchKey(0, launch[0]): 50, LaunchKey(1, launch[1]): 201, LaunchKey(2, launch[2]): 52}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("launched %v, want %v", got, want)
	}
}

// Windows niriban did not record (an older version opened them, or the user did) are left alone.
func TestOpenWithoutRecordOnlyFocuses(t *testing.T) {
	f := &fakeControl{ws: []wm.Workspace{{ID: 3, Name: "OPS-12", Occupied: true}}, on: map[uint64][]uint64{}}
	got, err := Open(f, "OPS-12", [][]string{{"foot"}}, nil)
	if err != nil || len(got) != 0 || !slices.Equal(spawns(f.calls), []string{"focus OPS-12"}) {
		t.Fatalf("err %v, launched %v, calls %q", err, got, f.calls)
	}
}

func TestOpenReportsCompositorFailure(t *testing.T) {
	f := &fakeControl{err: errors.New("not running")}
	if _, err := Open(f, "OPS-12", nil, nil); err == nil || !strings.Contains(err.Error(), "not running") {
		t.Fatalf("err %v", err)
	}
}

func TestCloseNeedsTheWorkspace(t *testing.T) {
	f := &fakeControl{ws: []wm.Workspace{{ID: 3, Name: "OPS-12"}}}
	if err := Close(f, "OPS-99"); err == nil {
		t.Fatal("closing a missing workspace succeeded")
	}
	if err := Close(f, "OPS-12"); err != nil || !slices.Equal(f.calls, []string{"release OPS-12"}) {
		t.Fatalf("err %v calls %q", err, f.calls)
	}
}
