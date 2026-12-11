package sway

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jmeekerdev/niriban/internal/ticketws"
	"github.com/jmeekerdev/niriban/internal/wm"
)

// fakeSway serves a tree over the i3-ipc protocol, records commands, and can push events to subscribers.
type fakeSway struct {
	mu       sync.Mutex
	tree     string
	commands []string
	onCmd    func(f *fakeSway, cmd string) // runs under mu
	subs     []*conn
}

func (f *fakeSway) listen(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sway.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(&conn{c})
		}
	}()
	return path
}

func (f *fakeSway) serve(c *conn) {
	defer c.Close()
	for {
		typ, body, err := c.read()
		if err != nil {
			return
		}
		f.mu.Lock()
		var reply string
		switch typ {
		case getTree:
			reply = f.tree
		case getVersion:
			reply = `{"human_readable":"1.10.1"}`
		case subscribe:
			f.subs = append(f.subs, c)
			reply = `{"success":true}`
		case runCommand:
			f.commands = append(f.commands, string(body))
			if f.onCmd != nil {
				f.onCmd(f, string(body))
			}
			reply = `[{"success":true}]`
		}
		f.mu.Unlock()
		c.send(typ, []byte(reply))
	}
}

func (f *fakeSway) push(tree string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tree = tree
	for _, c := range f.subs {
		c.send(eventBit|3, []byte(`{"change":"focus"}`))
	}
}

func fixture(t *testing.T) string {
	b, err := os.ReadFile("testdata/tree.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSnapshotFlattensTheTree(t *testing.T) {
	var root node
	if err := json.Unmarshal([]byte(fixture(t)), &root); err != nil {
		t.Fatal(err)
	}
	ws, wins := root.snapshot()
	want := []wm.Workspace{
		{ID: 4, Idx: 1, Name: "1", Output: "eDP-1", Focused: true, Occupied: true},
		{ID: 6, Name: "OPS-12", Output: "eDP-1", Occupied: true},
		{ID: 8, Idx: 2, Name: "2", Output: "HDMI-A-1"},
	}
	if !slices.Equal(ws, want) {
		t.Fatalf("workspaces %+v", ws)
	}
	wantWins := []wm.Window{
		{ID: 40, AppID: "org.keepassxc.KeePassXC", Title: "vault", PID: 900, Floating: true},
		{ID: 10, AppID: "foot", Title: "vim", PID: 77, WorkspaceID: 4, Focused: true},
		{ID: 11, AppID: "steam", Title: "Steam", PID: 88, WorkspaceID: 4, Floating: true},
		{ID: 13, AppID: "brave-browser", Title: "OPS-12 - Jira", PID: 99, WorkspaceID: 6},
	}
	if !slices.Equal(wins, wantWins) {
		t.Fatalf("windows %+v", wins)
	}
}

func TestEventsSnapshotOnEveryChange(t *testing.T) {
	f := &fakeSway{tree: fixture(t)}
	s, err := At(f.listen(t)).Events(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	tr := wm.NewTracker()
	next := func() []wm.Change {
		u, err := s.Next()
		if err != nil {
			t.Fatal(err)
		}
		ch, _ := u(tr)
		return ch
	}
	if ch := next(); len(ch) != 4 {
		t.Fatalf("initial snapshot: %+v", ch)
	}
	if foc := tr.Focused(); foc == nil || foc.PID != 77 || foc.WorkspaceName != "1" || foc.Output != "eDP-1" {
		t.Fatalf("focus %+v", foc)
	}
	// focus moves to the ticket's browser and the terminal closes
	tree := strings.Replace(fixture(t), `"pid":77,"focused":true`, `"pid":77,"focused":false`, 1)
	tree = strings.Replace(tree, `"pid":99,"focused":false`, `"pid":99,"focused":true`, 1)
	tree = strings.Replace(tree, `{"id":10,"type":"con","app_id":"foot","name":"vim","pid":77,"focused":false,"nodes":[],"floating_nodes":[]}`, ``, 1)
	tree = strings.Replace(tree, `"focus":[4,6]`, `"focus":[6,4]`, 1)
	go f.push(tree)
	ch := next()
	if len(ch) != 1 || ch[0].Kind != wm.Closed || ch[0].Window.ID != 10 {
		t.Fatalf("changes %+v", ch)
	}
	if foc := tr.Focused(); foc == nil || foc.WindowID != 13 || foc.WorkspaceName != "OPS-12" {
		t.Fatalf("focus %+v", foc)
	}
}

func TestVersion(t *testing.T) {
	f := &fakeSway{}
	if v, err := At(f.listen(t)).Version(context.Background()); err != nil || v != "1.10.1" {
		t.Fatalf("%q %v", v, err)
	}
}

func TestOpenSwitchesToTheTicketWorkspaceAndLaunchesThere(t *testing.T) {
	f := &fakeSway{tree: fixture(t)}
	// sway creates the workspace on switching, and the spawned window appears on it
	f.onCmd = func(f *fakeSway, cmd string) {
		if cmd == `workspace "OPS-7"` && !strings.Contains(f.tree, `"OPS-7"`) {
			f.tree = strings.Replace(f.tree, `{"id":8,`, `{"id":9,"type":"workspace","name":"OPS-7","num":-1,"focus":[],"nodes":[],"floating_nodes":[]},{"id":8,`, 1)
		}
		if strings.Contains(cmd, "exec") {
			f.tree = strings.Replace(f.tree, `"name":"OPS-7","num":-1,"focus":[],"nodes":[]`,
				`"name":"OPS-7","num":-1,"focus":[],"nodes":[{"id":30,"type":"con","app_id":"foot","name":"x","pid":5,"nodes":[],"floating_nodes":[]}]`, 1)
		}
	}
	got, err := ticketws.Open(At(f.listen(t)), "OPS-7", [][]string{{"foot", "-D", "/w/it's here"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{`workspace "OPS-7"`, `workspace "OPS-7"`, `workspace "OPS-7"; exec "foot -D /w/it\'s\ here"`}
	if !slices.Equal(f.commands, want) {
		t.Fatalf("commands %q", f.commands)
	}
	if len(got) != 1 {
		t.Fatalf("launched %v", got)
	}
}

func TestCloseRenamesTheTicketWorkspaceToAFreeNumber(t *testing.T) {
	f := &fakeSway{tree: fixture(t)}
	if err := ticketws.Close(At(f.listen(t)), "OPS-12"); err != nil {
		t.Fatal(err)
	}
	if want := []string{`rename workspace "OPS-12" to "3"`}; !slices.Equal(f.commands, want) {
		t.Fatalf("commands %q", f.commands)
	}
}

func TestCommandFailureIsReported(t *testing.T) {
	f := &fakeSway{tree: fixture(t)}
	path := f.listen(t)
	f.onCmd = func(*fakeSway, string) {}
	s := At(path)
	// a reply with success false
	ln, _ := net.Listen("unix", path+".bad")
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		cc := &conn{c}
		typ, _, _ := cc.read()
		cc.send(typ, []byte(`[{"success":false,"error":"Unknown command"}]`))
	}()
	s.socket = path + ".bad"
	if err := s.Focus("x"); err == nil || !strings.Contains(err.Error(), "Unknown command") {
		t.Fatalf("err %v", err)
	}
}
