// Package hyprland is niriban's backend for Hyprland, over its request and event sockets.
package hyprland

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jmeekerdev/niriban/internal/wm"
)

// Hyprland talks to one Hyprland instance through the sockets in dir.
type Hyprland struct {
	dir     string
	luaOnce sync.Once
	lua     bool // dispatch takes Lua (Hyprland 0.57 and later)
}

// FromEnv uses $HYPRLAND_INSTANCE_SIGNATURE.
func FromEnv() (*Hyprland, error) { return FromEnvFunc(os.Getenv) }

// FromEnvFunc finds the instance's sockets under $XDG_RUNTIME_DIR/hypr, or /tmp/hypr before Hyprland 0.40.
func FromEnvFunc(getenv func(string) string) (*Hyprland, error) {
	sig := getenv("HYPRLAND_INSTANCE_SIGNATURE")
	if sig == "" {
		return nil, errors.New("HYPRLAND_INSTANCE_SIGNATURE is not set: run this inside a Hyprland session")
	}
	dir := filepath.Join(getenv("XDG_RUNTIME_DIR"), "hypr", sig)
	if _, err := os.Stat(filepath.Join(dir, ".socket.sock")); err != nil && getenv("XDG_RUNTIME_DIR") != "" {
		if _, err := os.Stat(filepath.Join("/tmp/hypr", sig, ".socket.sock")); err == nil {
			dir = filepath.Join("/tmp/hypr", sig)
		}
	}
	return In(dir), nil
}

// In talks to the instance whose .socket.sock and .socket2.sock are in dir.
func In(dir string) *Hyprland { return &Hyprland{dir: dir} }

func (h *Hyprland) Name() string { return "hyprland" }

// request sends one command and returns the whole reply; Hyprland closes the connection after answering.
func (h *Hyprland) request(ctx context.Context, cmd string) ([]byte, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", filepath.Join(h.dir, ".socket.sock"))
	if err != nil {
		return nil, err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(c, cmd); err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(c, 64<<20))
}

func (h *Hyprland) query(ctx context.Context, what string, out any) error {
	b, err := h.request(ctx, "j/"+what)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("hyprland %s: %w", what, err)
	}
	return nil
}

// dispatch runs a dispatcher, in whichever syntax this Hyprland takes; it answers "ok" or an error message.
func (h *Hyprland) dispatch(legacy, lua string) error {
	h.luaOnce.Do(func() { h.lua = h.raw("hl.dsp.no_op()") == nil })
	if h.lua {
		return h.raw(lua)
	}
	return h.raw(legacy)
}

func (h *Hyprland) raw(args string) error {
	b, err := h.request(context.Background(), "dispatch "+args)
	if err != nil {
		return err
	}
	if r := strings.TrimSpace(string(b)); r != "ok" {
		return fmt.Errorf("hyprland: dispatch %s: %s", args, r)
	}
	return nil
}

// Version asks Hyprland for its release tag.
func (h *Hyprland) Version(ctx context.Context) (string, error) {
	var v struct{ Tag, Version string }
	if err := h.query(ctx, "version", &v); err != nil {
		return "", err
	}
	return strings.TrimPrefix(cmpOr(v.Tag, v.Version), "v"), nil
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

type client struct {
	Address   string `json:"address"`
	Mapped    *bool  `json:"mapped"`
	Workspace wsRef  `json:"workspace"`
	Floating  bool   `json:"floating"`
	Class     string `json:"class"`
	Title     string `json:"title"`
	PID       int    `json:"pid"`
}

// wsRef identifies a workspace: by numeric id, or (Hyprland 0.57 on, for named ones) by address only.
type wsRef struct {
	ID      *int64 `json:"id"`
	Address string `json:"address"`
	Name    string `json:"name"`
	Type    string `json:"type"`
}

type workspace struct {
	wsRef
	Monitor string `json:"monitor"`
	Windows int    `json:"windows"`
}

// key maps a workspace onto wm's ids: signed ids as they are, address-only ones by hash, kept under 2^53 for JSON.
func (r wsRef) key() uint64 {
	if r.ID != nil {
		return uint64(*r.ID)
	}
	f := fnv.New64a()
	f.Write([]byte(r.Address))
	return f.Sum64()&(1<<52-1) | 1<<52
}

func (r wsRef) special() bool { return r.Type == "special" || strings.HasPrefix(r.Name, "special:") }

// idx is the workspace's number, or 0 for a named one.
func (r wsRef) idx() int {
	if r.ID != nil {
		return int(max(*r.ID, 0))
	}
	n, _ := strconv.Atoi(r.Name)
	return max(n, 0)
}

func windowID(addr string) uint64 {
	n, _ := strconv.ParseUint(strings.TrimPrefix(addr, "0x"), 16, 64)
	return n
}

// snapshot reads every window and workspace; special (scratchpad) workspaces count as none.
func (h *Hyprland) snapshot(ctx context.Context) ([]wm.Workspace, []wm.Window, error) {
	var clients []client
	var spaces []workspace
	var active struct{ Address string }
	var current wsRef
	for what, out := range map[string]any{"clients": &clients, "workspaces": &spaces, "activewindow": &active, "activeworkspace": &current} {
		if err := h.query(ctx, what, out); err != nil {
			return nil, nil, err
		}
	}
	var ws []wm.Workspace
	shown := map[uint64]bool{}
	for _, s := range spaces {
		if s.special() {
			continue
		}
		shown[s.key()] = true
		ws = append(ws, wm.Workspace{ID: s.key(), Idx: s.idx(), Name: s.Name, Output: s.Monitor,
			Focused: s.key() == current.key(), Occupied: s.Windows > 0})
	}
	wins := make([]wm.Window, 0, len(clients))
	for _, c := range clients {
		if c.Mapped != nil && !*c.Mapped {
			continue
		}
		w := wm.Window{ID: windowID(c.Address), AppID: c.Class, Title: c.Title, PID: c.PID,
			Focused: c.Address == active.Address, Floating: c.Floating}
		if shown[c.Workspace.key()] { // a window on a special (scratchpad) workspace is on none
			w.WorkspaceID = c.Workspace.key()
		}
		wins = append(wins, w)
	}
	return ws, wins, nil
}

// watched are the events after which the windows or workspaces may differ.
var watched = map[string]bool{
	"openwindow": true, "closewindow": true, "activewindow": true, "activewindowv2": true, "windowtitle": true,
	"windowtitlev2": true, "workspace": true, "workspacev2": true, "focusedmon": true, "focusedmonv2": true,
	"movewindow": true, "movewindowv2": true, "renameworkspace": true, "createworkspace": true,
	"createworkspacev2": true, "destroyworkspace": true, "destroyworkspacev2": true, "changefloatingmode": true,
	"moveworkspace": true, "moveworkspacev2": true,
}

// Events reads Hyprland's event socket; each relevant event yields a fresh snapshot.
func (h *Hyprland) Events(ctx context.Context) (wm.Stream, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", filepath.Join(h.dir, ".socket2.sock"))
	if err != nil {
		return nil, err
	}
	sc := bufio.NewScanner(c)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	return &stream{h: h, conn: c, sc: sc}, nil
}

type stream struct {
	h      *Hyprland
	conn   net.Conn
	sc     *bufio.Scanner
	primed bool
}

func (s *stream) Next() (wm.Update, error) {
	for s.primed {
		if !s.sc.Scan() {
			return nil, errors.Join(errors.New("hyprland event stream closed"), s.sc.Err())
		}
		name, _, _ := strings.Cut(s.sc.Text(), ">>")
		if watched[name] {
			break
		}
	}
	s.primed = true
	ws, wins, err := s.h.snapshot(context.Background())
	if err != nil {
		return nil, err
	}
	return func(t *wm.Tracker) ([]wm.Change, error) {
		t.SetWorkspaces(ws)
		return t.SetWindows(wins), nil
	}, nil
}

func (s *stream) Close() error { return s.conn.Close() }
