// Package sway is niriban's backend for sway, over its i3-compatible IPC socket.
package sway

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jmeekerdev/niriban/internal/wm"
)

// Sway talks to one sway instance.
type Sway struct{ socket string }

// FromEnv uses $SWAYSOCK.
func FromEnv() (*Sway, error) { return FromEnvFunc(os.Getenv) }

// FromEnvFunc uses SWAYSOCK as getenv reports it.
func FromEnvFunc(getenv func(string) string) (*Sway, error) {
	path := getenv("SWAYSOCK")
	if path == "" {
		return nil, errors.New("SWAYSOCK is not set: run this inside a sway session")
	}
	return At(path), nil
}

// At talks to the sway instance listening on socket.
func At(socket string) *Sway { return &Sway{socket} }

func (s *Sway) Name() string { return "sway" }

// Version asks sway for its version.
func (s *Sway) Version(ctx context.Context) (string, error) {
	var v struct {
		Human string `json:"human_readable"`
	}
	if err := s.do(ctx, getVersion, nil, &v); err != nil {
		return "", err
	}
	return v.Human, nil
}

// do sends one request on a fresh connection.
func (s *Sway) do(ctx context.Context, typ uint32, payload []byte, out any) error {
	c, err := dial(ctx, s.socket)
	if err != nil {
		return err
	}
	defer c.Close()
	return c.request(typ, payload, out)
}

// Events subscribes to window and workspace changes; each one yields a fresh snapshot of the tree.
func (s *Sway) Events(ctx context.Context) (wm.Stream, error) {
	ev, err := dial(ctx, s.socket)
	if err != nil {
		return nil, err
	}
	var ok struct{ Success bool }
	if err := ev.request(subscribe, []byte(`["window","workspace"]`), &ok); err != nil || !ok.Success {
		ev.Close()
		return nil, errors.Join(errors.New("sway: subscribe failed"), err)
	}
	q, err := dial(ctx, s.socket)
	if err != nil {
		ev.Close()
		return nil, err
	}
	return &stream{events: ev, query: q}, nil
}

type stream struct {
	events, query *conn
	primed        bool
}

func (s *stream) Next() (wm.Update, error) {
	if s.primed {
		if _, _, err := s.events.read(); err != nil {
			return nil, err
		}
	}
	s.primed = true
	var root node
	if err := s.query.request(getTree, nil, &root); err != nil {
		return nil, err
	}
	ws, wins := root.snapshot()
	return func(t *wm.Tracker) ([]wm.Change, error) {
		t.SetWorkspaces(ws)
		return t.SetWindows(wins), nil
	}, nil
}

func (s *stream) Close() error { return errors.Join(s.events.Close(), s.query.Close()) }

// node is one container in sway's layout tree.
type node struct {
	ID       uint64                  `json:"id"`
	Type     string                  `json:"type"`
	Name     *string                 `json:"name"`
	Num      int                     `json:"num"`
	AppID    *string                 `json:"app_id"`
	PID      int                     `json:"pid"`
	Focused  bool                    `json:"focused"`
	Focus    []uint64                `json:"focus"`
	Props    *struct{ Class string } `json:"window_properties"`
	Nodes    []node                  `json:"nodes"`
	Floating []node                  `json:"floating_nodes"`
}

const scratchpad = "__i3"

// snapshot flattens the tree; the focused workspace follows the focus stack, so it holds even when a panel has the keyboard.
func (root *node) snapshot() ([]wm.Workspace, []wm.Window) {
	var ws []wm.Workspace
	var wins []wm.Window
	focusedOut := first(root.Focus)
	for _, out := range root.Nodes {
		for _, w := range out.Nodes {
			if w.Type != "workspace" {
				continue
			}
			id := w.ID
			if out.name() == scratchpad {
				id = 0 // hidden scratchpad windows belong to no workspace
			} else {
				ws = append(ws, wm.Workspace{ID: w.ID, Idx: max(w.Num, 0), Name: w.name(), Output: out.name(),
					Focused: out.ID == focusedOut && w.ID == first(out.Focus), Occupied: w.holdsWindow()})
			}
			w.windows(id, &wins)
		}
	}
	return ws, wins
}

func (n *node) windows(ws uint64, into *[]wm.Window) {
	for i, kids := range [][]node{n.Nodes, n.Floating} {
		for _, c := range kids {
			if len(c.Nodes) == 0 && len(c.Floating) == 0 && c.Type != "workspace" {
				*into = append(*into, wm.Window{ID: c.ID, AppID: c.appID(), Title: c.name(), PID: c.PID,
					WorkspaceID: ws, Focused: c.Focused, Floating: i == 1 || c.Type == "floating_con"})
				continue
			}
			c.windows(ws, into)
		}
	}
}

func (n *node) holdsWindow() bool {
	var wins []wm.Window
	n.windows(n.ID, &wins)
	return len(wins) > 0
}

func (n *node) name() string {
	if n.Name == nil {
		return ""
	}
	return *n.Name
}

// appID is the Wayland app id, or the X11 class for XWayland windows.
func (n *node) appID() string {
	if n.AppID != nil {
		return *n.AppID
	}
	if n.Props != nil {
		return n.Props.Class
	}
	return ""
}

func first(ids []uint64) uint64 {
	if len(ids) == 0 {
		return 0
	}
	return ids[0]
}

// command runs sway commands and reports the first that failed.
func (s *Sway) command(cmd string) error {
	var res []struct {
		Success bool   `json:"success"`
		Error   string `json:"error"`
	}
	if err := s.do(context.Background(), runCommand, []byte(cmd), &res); err != nil {
		return err
	}
	for _, r := range res {
		if !r.Success {
			return fmt.Errorf("sway: %s: %s", cmd, r.Error)
		}
	}
	return nil
}

// quote makes s one argument to a sway command.
func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
