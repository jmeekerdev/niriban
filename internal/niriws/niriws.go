// Package niriws gives a ticket its own named Niri workspace, over Niri's IPC socket.
package niriws

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jmeekerdev/niriban/internal/collect/niri"
)

// Requester sends one Niri IPC request and decodes the Ok reply into out (may be nil).
type Requester func(req any, out any) error

// Socket talks to the Niri instance in $NIRI_SOCKET; no niri binary on PATH is needed.
func Socket() (Requester, error) {
	path := os.Getenv("NIRI_SOCKET")
	if path == "" {
		return nil, errors.New("NIRI_SOCKET is not set: run this inside a niri session")
	}
	return func(req, out any) error { return niri.Request(context.Background(), path, req, out) }, nil
}

type workspace struct {
	ID           uint64  `json:"id"`
	Idx          int     `json:"idx"`
	Name         *string `json:"name"`
	Output       *string `json:"output"`
	IsFocused    bool    `json:"is_focused"`
	ActiveWindow *uint64 `json:"active_window_id"`
}

type obj = map[string]any

func action(name string, args obj) obj { return obj{"Action": obj{name: args}} }

// Open focuses the workspace named key, or names the focused output's empty workspace after it.
// It spawns launch there unless the ticket's workspace already has windows.
func Open(req Requester, key string, launch [][]string) error {
	ws, err := list(req)
	if err != nil {
		return err
	}
	w := named(ws, key)
	if w == nil {
		if w, err = emptyOnFocusedOutput(ws); err != nil {
			return err
		}
		if err := req(action("SetWorkspaceName", obj{"name": key, "workspace": obj{"Index": w.Idx}}), nil); err != nil {
			return err
		}
	} else if w.ActiveWindow != nil {
		launch = nil
	}
	if err := req(action("FocusWorkspace", obj{"reference": obj{"Name": key}}), nil); err != nil {
		return err
	}
	for _, argv := range launch {
		if err := spawnAndWait(req, w.ID, argv); err != nil {
			return err
		}
	}
	return nil
}

var (
	waitFor   = 10 * time.Second // per command; one that opens no window of its own only delays the rest
	pollEvery = 100 * time.Millisecond
)

// spawnAndWait runs argv and waits until a new window shows up on the workspace, so windows open in launch order.
func spawnAndWait(req Requester, wsID uint64, argv []string) error {
	before, err := windowsOn(req, wsID)
	if err != nil {
		return err
	}
	if err := req(action("Spawn", obj{"command": argv}), nil); err != nil {
		return err
	}
	for deadline := time.Now().Add(waitFor); time.Now().Before(deadline); time.Sleep(pollEvery) {
		if n, err := windowsOn(req, wsID); err != nil || n > before {
			return err
		}
	}
	return nil
}

func windowsOn(req Requester, wsID uint64) (int, error) {
	var out struct {
		Windows []struct {
			WorkspaceID *uint64 `json:"workspace_id"`
		}
	}
	if err := req("Windows", &out); err != nil {
		return 0, err
	}
	n := 0
	for _, w := range out.Windows {
		if w.WorkspaceID != nil && *w.WorkspaceID == wsID {
			n++
		}
	}
	return n, nil
}

// Close drops the workspace's name; Niri removes it once it is empty.
func Close(req Requester, key string) error {
	ws, err := list(req)
	if err != nil {
		return err
	}
	if named(ws, key) == nil {
		return fmt.Errorf("no workspace named %s", key)
	}
	return req(action("UnsetWorkspaceName", obj{"reference": obj{"Name": key}}), nil)
}

func list(req Requester) ([]workspace, error) {
	var out struct{ Workspaces []workspace }
	if err := req("Workspaces", &out); err != nil {
		return nil, err
	}
	return out.Workspaces, nil
}

func named(ws []workspace, name string) *workspace {
	for i := range ws {
		if ws[i].Name != nil && *ws[i].Name == name {
			return &ws[i]
		}
	}
	return nil
}

// emptyOnFocusedOutput is the last unnamed, windowless workspace on the focused output.
func emptyOnFocusedOutput(ws []workspace) (*workspace, error) {
	var out *string
	for _, w := range ws {
		if w.IsFocused {
			out = w.Output
		}
	}
	var best *workspace
	for i, w := range ws {
		if w.ActiveWindow == nil && w.Name == nil && w.Output != nil && out != nil && *w.Output == *out && (best == nil || w.Idx > best.Idx) {
			best = &ws[i]
		}
	}
	if best == nil {
		return nil, errors.New("no empty workspace on the focused output")
	}
	return best, nil
}
