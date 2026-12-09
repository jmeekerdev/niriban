// Package niriws gives a ticket its own named Niri workspace, over Niri's IPC socket.
package niriws

import (
	"context"
	"errors"
	"fmt"
	"os"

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
	if w := named(ws, key); w == nil {
		idx, err := emptyOnFocusedOutput(ws)
		if err != nil {
			return err
		}
		if err := req(action("SetWorkspaceName", obj{"name": key, "workspace": obj{"Index": idx}}), nil); err != nil {
			return err
		}
	} else if w.ActiveWindow != nil {
		launch = nil
	}
	if err := req(action("FocusWorkspace", obj{"reference": obj{"Name": key}}), nil); err != nil {
		return err
	}
	for _, argv := range launch {
		if err := req(action("Spawn", obj{"command": argv}), nil); err != nil {
			return err
		}
	}
	return nil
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

// emptyOnFocusedOutput is the index of the last unnamed, windowless workspace on the focused output.
func emptyOnFocusedOutput(ws []workspace) (int, error) {
	var out *string
	for _, w := range ws {
		if w.IsFocused {
			out = w.Output
		}
	}
	best := 0
	for _, w := range ws {
		if w.ActiveWindow == nil && w.Name == nil && w.Output != nil && out != nil && *w.Output == *out && w.Idx > best {
			best = w.Idx
		}
	}
	if best == 0 {
		return 0, errors.New("no empty workspace on the focused output")
	}
	return best, nil
}
