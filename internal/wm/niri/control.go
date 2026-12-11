package niri

import (
	"errors"

	"github.com/jmeekerdev/niriban/internal/wm"
)

type obj = map[string]any

func action(name string, args obj) obj { return obj{"Action": obj{name: args}} }

// Workspaces lists niri's workspaces.
func (n *Niri) Workspaces() ([]wm.Workspace, error) {
	var out struct{ Workspaces []workspace }
	if err := n.req("Workspaces", &out); err != nil {
		return nil, err
	}
	ws := make([]wm.Workspace, len(out.Workspaces))
	for i, w := range out.Workspaces {
		ws[i] = w.generic()
	}
	return ws, nil
}

// WindowsOn lists the ids of the windows on ws.
func (n *Niri) WindowsOn(ws wm.Workspace) ([]uint64, error) {
	var out struct{ Windows []window }
	if err := n.req("Windows", &out); err != nil {
		return nil, err
	}
	var ids []uint64
	for _, w := range out.Windows {
		if w.WorkspaceID != nil && *w.WorkspaceID == ws.ID {
			ids = append(ids, w.ID)
		}
	}
	return ids, nil
}

// Claim names the focused output's last unnamed, empty workspace after key.
func (n *Niri) Claim(key string, all []wm.Workspace) (wm.Workspace, error) {
	w, err := emptyOnFocusedOutput(all)
	if err != nil {
		return wm.Workspace{}, err
	}
	if err := n.req(action("SetWorkspaceName", obj{"name": key, "workspace": obj{"Index": w.Idx}}), nil); err != nil {
		return wm.Workspace{}, err
	}
	w.Name = key
	return w, nil
}

// Focus switches to the workspace named key.
func (n *Niri) Focus(key string) error {
	return n.req(action("FocusWorkspace", obj{"reference": obj{"Name": key}}), nil)
}

// Spawn runs argv; niri opens it on the focused workspace, which Open has just made ws.
func (n *Niri) Spawn(_ wm.Workspace, argv []string) error {
	return n.req(action("Spawn", obj{"command": argv}), nil)
}

// Release drops the workspace's name; niri removes it once it is empty.
func (n *Niri) Release(key string) error {
	return n.req(action("UnsetWorkspaceName", obj{"reference": obj{"Name": key}}), nil)
}

// KeepsEmptyNamed: niri keeps a named workspace after its last window closes.
func (n *Niri) KeepsEmptyNamed() bool { return true }

func emptyOnFocusedOutput(ws []wm.Workspace) (wm.Workspace, error) {
	out := ""
	for _, w := range ws {
		if w.Focused {
			out = w.Output
		}
	}
	best := -1
	for i, w := range ws {
		if !w.Occupied && w.Name == "" && w.Output != "" && w.Output == out && (best < 0 || w.Idx > ws[best].Idx) {
			best = i
		}
	}
	if best < 0 {
		return wm.Workspace{}, errors.New("no empty workspace on the focused output")
	}
	return ws[best], nil
}
