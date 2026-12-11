package sway

import (
	"context"

	"github.com/jmeekerdev/niriban/internal/wm"
)

func (s *Sway) snapshot() ([]wm.Workspace, []wm.Window, error) {
	var root node
	if err := s.do(context.Background(), getTree, nil, &root); err != nil {
		return nil, nil, err
	}
	ws, wins := root.snapshot()
	return ws, wins, nil
}

// Workspaces lists sway's workspaces.
func (s *Sway) Workspaces() ([]wm.Workspace, error) {
	ws, _, err := s.snapshot()
	return ws, err
}

// WindowsOn lists the ids of the windows on ws.
func (s *Sway) WindowsOn(ws wm.Workspace) ([]uint64, error) {
	_, wins, err := s.snapshot()
	var ids []uint64
	for _, w := range wins {
		if w.WorkspaceID == ws.ID {
			ids = append(ids, w.ID)
		}
	}
	return ids, err
}

// Claim switches to a new workspace named key; sway creates it on the focused output.
func (s *Sway) Claim(key string, _ []wm.Workspace) (wm.Workspace, error) {
	if err := s.Focus(key); err != nil {
		return wm.Workspace{}, err
	}
	ws, err := s.Workspaces()
	for _, w := range ws {
		if w.Name == key {
			return w, nil
		}
	}
	return wm.Workspace{}, err
}

// Focus switches to the workspace named key.
func (s *Sway) Focus(key string) error { return s.command("workspace " + quote(key)) }

// Spawn switches to ws and runs argv there, so sway places its window on ws even if focus moves on.
// sway keeps the escapes inside exec's quotes and strips only the quotes themselves.
func (s *Sway) Spawn(ws wm.Workspace, argv []string) error {
	return s.command("workspace " + quote(ws.Name) + "; exec \"" + wm.ShellEscape(argv) + "\"")
}

// Release renames the workspace to the lowest free number; sway removes empty workspaces by itself.
func (s *Sway) Release(key string) error {
	ws, err := s.Workspaces()
	if err != nil {
		return err
	}
	return s.command("rename workspace " + quote(key) + " to " + quote(wm.FreeNumber(ws)))
}

// KeepsEmptyNamed: sway drops an empty workspace once it loses focus.
func (s *Sway) KeepsEmptyNamed() bool { return false }
