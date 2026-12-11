package hyprland

import (
	"context"
	"encoding/json"
	"io"
	"maps"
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

// fakeHypr answers j/ queries from its state, records dispatches, and serves events on .socket2.sock.
type fakeHypr struct {
	mu         sync.Mutex
	clients    []map[string]any
	workspaces []map[string]any
	active     string
	current    int64
	dispatched []string
	onDispatch func(f *fakeHypr, args string) // runs under mu
	lua        bool                           // dispatch takes Lua, as from Hyprland 0.57
	currentRef map[string]any                 // overrides current in j/activeworkspace
	events     chan string
}

func (f *fakeHypr) start(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	req, err := net.Listen("unix", filepath.Join(dir, ".socket.sock"))
	if err != nil {
		t.Fatal(err)
	}
	ev, err := net.Listen("unix", filepath.Join(dir, ".socket2.sock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { req.Close(); ev.Close() })
	f.events = make(chan string, 10)
	go func() {
		for {
			c, err := req.Accept()
			if err != nil {
				return
			}
			go f.answer(c)
		}
	}()
	go func() {
		c, err := ev.Accept()
		if err != nil {
			return
		}
		for line := range f.events {
			io.WriteString(c, line+"\n")
		}
	}()
	return dir
}

func (f *fakeHypr) answer(c net.Conn) {
	defer c.Close()
	buf := make([]byte, 4096)
	n, _ := c.Read(buf)
	cmd := string(buf[:n])
	f.mu.Lock()
	defer f.mu.Unlock()
	var reply any
	switch cmd {
	case "j/clients":
		reply = f.clients
	case "j/workspaces":
		reply = f.workspaces
	case "j/activewindow":
		reply = map[string]any{}
		if f.active != "" {
			reply = map[string]any{"address": f.active}
		}
	case "j/activeworkspace":
		reply = map[string]any{"id": f.current}
		if f.currentRef != nil {
			reply = f.currentRef
		} else if f.lua && f.current < 0 { // named workspaces have no id from 0.57 on
			for _, w := range f.workspaces {
				if w["id"] == f.current {
					reply = map[string]any{"address": w["name"], "name": w["name"]}
				}
			}
		}
	case "j/version":
		reply = map[string]any{"tag": "v0.45.2"}
	default:
		if args, ok := strings.CutPrefix(cmd, "dispatch "); ok {
			if strings.HasPrefix(args, "hl.") != f.lua {
				io.WriteString(c, "error: wrong dispatch syntax")
				return
			}
			if args == "hl.dsp.no_op()" {
				io.WriteString(c, "ok")
				return
			}
			f.dispatched = append(f.dispatched, args)
			if f.onDispatch != nil {
				f.onDispatch(f, args)
			}
			io.WriteString(c, "ok")
			return
		}
		io.WriteString(c, "unknown request")
		return
	}
	json.NewEncoder(c).Encode(reply)
}

func win(addr string, ws int64, class, title string, pid int) map[string]any {
	return map[string]any{"address": addr, "mapped": true, "workspace": map[string]any{"id": ws}, "floating": false,
		"class": class, "title": title, "pid": pid}
}

func space(id int64, name, mon string, n int) map[string]any {
	return map[string]any{"id": id, "name": name, "monitor": mon, "windows": n}
}

func desk() *fakeHypr {
	return &fakeHypr{
		clients: []map[string]any{
			win("0x55aa01", 1, "foot", "vim", 77),
			win("0x55aa02", -1337, "brave-browser", "OPS-12 - Jira", 99),
			win("0x55aa03", -98, "org.keepassxc.KeePassXC", "vault", 900),
		},
		workspaces: []map[string]any{space(1, "1", "eDP-1", 1), space(-1337, "OPS-12", "eDP-1", 1), space(-98, "special:magic", "eDP-1", 1)},
		active:     "0x55aa01",
		current:    1,
	}
}

func TestSnapshotReadsWindowsAndWorkspaces(t *testing.T) {
	f := desk()
	ws, wins, err := In(f.start(t)).snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	named := uint64(1<<64 - 1337)
	if want := []wm.Workspace{{ID: 1, Idx: 1, Name: "1", Output: "eDP-1", Focused: true, Occupied: true},
		{ID: named, Name: "OPS-12", Output: "eDP-1", Occupied: true}}; !slices.Equal(ws, want) {
		t.Fatalf("workspaces %+v", ws)
	}
	want := []wm.Window{
		{ID: 0x55aa01, AppID: "foot", Title: "vim", PID: 77, WorkspaceID: 1, Focused: true},
		{ID: 0x55aa02, AppID: "brave-browser", Title: "OPS-12 - Jira", PID: 99, WorkspaceID: named},
		{ID: 0x55aa03, AppID: "org.keepassxc.KeePassXC", Title: "vault", PID: 900},
	}
	if !slices.Equal(wins, want) {
		t.Fatalf("windows %+v", wins)
	}
}

func TestEventsSnapshotAfterRelevantEvents(t *testing.T) {
	f := desk()
	s, err := In(f.start(t)).Events(context.Background())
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
	if ch := next(); len(ch) != 3 || tr.Focused().PID != 77 {
		t.Fatalf("initial: %+v focus %+v", ch, tr.Focused())
	}
	f.mu.Lock()
	f.active, f.current = "0x55aa02", -1337
	f.mu.Unlock()
	f.events <- "submap>>"
	f.events <- "activewindowv2>>55aa02"
	next()
	if foc := tr.Focused(); foc == nil || foc.WindowID != 0x55aa02 || foc.WorkspaceName != "OPS-12" {
		t.Fatalf("focus %+v", foc)
	}
}

func TestVersion(t *testing.T) {
	f := desk()
	if v, err := In(f.start(t)).Version(context.Background()); err != nil || v != "0.45.2" {
		t.Fatalf("%q %v", v, err)
	}
}

func TestOpenCreatesTheNamedWorkspaceAndLaunchesOntoIt(t *testing.T) {
	f := desk()
	f.onDispatch = func(f *fakeHypr, args string) {
		if args == "workspace name:OPS-7" && len(f.workspaces) == 3 {
			f.workspaces = append(f.workspaces, space(-1338, "OPS-7", "eDP-1", 0))
			f.current = -1338
		}
		if strings.HasPrefix(args, "exec ") {
			f.clients = append(f.clients, win("0x55aa09", -1338, "foot", "x", 5))
		}
	}
	got, err := ticketws.Open(In(f.start(t)), "OPS-7", [][]string{{"foot", "-D", "/w/it's here"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"workspace name:OPS-7", "workspace name:OPS-7", `exec [workspace name:OPS-7 silent] 'foot' '-D' '/w/it'\''s here'`}
	if !slices.Equal(f.dispatched, want) {
		t.Fatalf("dispatched %q", f.dispatched)
	}
	if want := (ticketws.Launched{ticketws.LaunchKey(0, []string{"foot", "-D", "/w/it's here"}): 0x55aa09}); !maps.Equal(got, want) {
		t.Fatalf("launched %v", got)
	}
}

func TestCloseRenamesTheTicketWorkspace(t *testing.T) {
	f := desk()
	if err := ticketws.Close(In(f.start(t)), "OPS-12"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"renameworkspace -1337 2"}; !slices.Equal(f.dispatched, want) {
		t.Fatalf("dispatched %q", f.dispatched)
	}
}

func TestDispatchErrorsAreReported(t *testing.T) {
	f := desk()
	h := In(f.start(t))
	os.Remove(filepath.Join(h.dir, ".socket.sock"))
	if err := h.Focus("x"); err == nil {
		t.Fatal("no error without a socket")
	}
}

func TestFromEnvFindsTheSockets(t *testing.T) {
	env := map[string]string{"HYPRLAND_INSTANCE_SIGNATURE": "sig", "XDG_RUNTIME_DIR": "/run/user/1"}
	h, err := FromEnvFunc(func(k string) string { return env[k] })
	if err != nil || h.dir != "/run/user/1/hypr/sig" {
		t.Fatalf("%+v %v", h, err)
	}
	if _, err := FromEnvFunc(func(string) string { return "" }); err == nil {
		t.Fatal("found Hyprland without a signature")
	}
}

// modern is desk as Hyprland 0.57 reports it: named workspaces carry only an address, specials a type.
func modern() *fakeHypr {
	ref := func(name, typ string) map[string]any {
		return map[string]any{"address": name, "name": name, "type": typ}
	}
	f := &fakeHypr{lua: true, active: "0x55aa02", current: -1337}
	f.clients = []map[string]any{
		{"address": "0x55aa01", "mapped": true, "workspace": map[string]any{"id": 1, "address": "1", "name": "1", "type": "normal"}, "class": "foot", "title": "vim", "pid": 77},
		{"address": "0x55aa02", "mapped": true, "workspace": ref("OPS-12", "normal"), "class": "brave-browser", "title": "Jira", "pid": 99},
		{"address": "0x55aa03", "mapped": true, "workspace": ref("special:magic", "special"), "class": "keepassxc", "title": "vault", "pid": 900},
	}
	f.workspaces = []map[string]any{
		{"id": 1, "address": "1", "name": "1", "type": "normal", "monitor": "WAYLAND-1", "windows": 1},
		{"id": -1337, "name": "OPS-12", "monitor": "WAYLAND-1", "windows": 1}, // id only for the fake's lookup
		{"address": "special:magic", "name": "special:magic", "type": "special", "monitor": "WAYLAND-1", "windows": 1},
	}
	return f
}

func TestSnapshotHandlesAddressOnlyWorkspaces(t *testing.T) {
	f := modern()
	f.workspaces[1] = map[string]any{"address": "OPS-12", "name": "OPS-12", "type": "normal", "monitor": "WAYLAND-1", "windows": 1}
	f.currentRef = map[string]any{"address": "OPS-12", "name": "OPS-12", "type": "normal"}
	ws, wins, err := In(f.start(t)).snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 2 || ws[1].Name != "OPS-12" || !ws[1].Focused || ws[1].ID < 1<<52 || ws[0].ID != 1 || ws[0].Idx != 1 {
		t.Fatalf("workspaces %+v", ws)
	}
	if wins[1].WorkspaceID != ws[1].ID || !wins[1].Focused || wins[2].WorkspaceID != 0 {
		t.Fatalf("windows %+v", wins)
	}
}

func TestOpenAndCloseInLua(t *testing.T) {
	f := modern()
	f.onDispatch = func(f *fakeHypr, args string) {
		if strings.HasPrefix(args, "hl.dsp.focus") && len(f.workspaces) == 3 {
			f.workspaces = append(f.workspaces, map[string]any{"address": "OPS-7", "name": "OPS-7", "type": "normal", "monitor": "WAYLAND-1"})
		}
		if strings.HasPrefix(args, "hl.dsp.exec_cmd") {
			f.clients = append(f.clients, map[string]any{"address": "0x55aa09", "mapped": true,
				"workspace": map[string]any{"address": "OPS-7", "name": "OPS-7"}, "class": "foot", "pid": 5})
		}
	}
	h := In(f.start(t))
	got, err := ticketws.Open(h, "OPS-7", [][]string{{"foot", "-T", `say "hi"`}}, nil)
	if err != nil || len(got) != 1 {
		t.Fatalf("open %v %v", got, err)
	}
	if err := ticketws.Close(h, "OPS-12"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`hl.dsp.focus({workspace = "name:OPS-7"})`,
		`hl.dsp.focus({workspace = "name:OPS-7"})`,
		`hl.dsp.exec_cmd("'foot' '-T' 'say \034hi\034'", {workspace = "name:OPS-7 silent"})`,
		`hl.dsp.workspace.rename({workspace = "name:OPS-12", name = "2"})`,
	}
	if !slices.Equal(f.dispatched, want) {
		t.Fatalf("dispatched %q", f.dispatched)
	}
}
