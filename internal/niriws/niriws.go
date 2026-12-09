// Package niriws gives a ticket its own named Niri workspace, over Niri's IPC socket.
package niriws

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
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
	return SocketAt(path), nil
}

// SocketAt talks to the Niri instance listening on path.
func SocketAt(path string) Requester {
	return func(req, out any) error { return niri.Request(context.Background(), path, req, out) }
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

// Launched maps each launch command, by LaunchKey, to the window it opened.
type Launched map[string]uint64

// LaunchKey identifies a launch command by position and argv, so editing the launch list forgets old windows.
func LaunchKey(i int, argv []string) string { return fmt.Sprintf("%d %q", i, argv) }

// Open focuses the workspace named key, or names the focused output's empty workspace after it.
// An empty workspace gets every launch command; one in use gets only those whose window, recorded in had,
// has closed. It returns the windows the ticket's launch commands now have.
func Open(req Requester, key string, launch [][]string, had Launched) (Launched, error) {
	ws, err := list(req)
	if err != nil {
		return nil, err
	}
	w := named(ws, key)
	if w == nil {
		if w, err = emptyOnFocusedOutput(ws); err != nil {
			return nil, err
		}
		if err := req(action("SetWorkspaceName", obj{"name": key, "workspace": obj{"Index": w.Idx}}), nil); err != nil {
			return nil, err
		}
	}
	on, err := windowsOn(req, w.ID)
	if err != nil {
		return nil, err
	}
	if err := req(action("FocusWorkspace", obj{"reference": obj{"Name": key}}), nil); err != nil {
		return nil, err
	}
	inUse := len(on) > 0 || w.ActiveWindow != nil
	got := Launched{}
	for i, argv := range launch {
		k := LaunchKey(i, argv)
		if id, ok := had[k]; inUse && (!ok || slices.Contains(on, id)) {
			if ok {
				got[k] = id
			}
			continue
		}
		id, err := spawnAndWait(req, w.ID, argv)
		if err != nil {
			return got, err
		}
		if id != 0 {
			got[k] = id
		}
	}
	return got, nil
}

var (
	waitFor   = 10 * time.Second // per command; one that opens no window of its own only delays the rest
	pollEvery = 100 * time.Millisecond
)

// spawnAndWait runs argv and returns the window it opens on the workspace, or 0 if none shows up in time;
// waiting keeps windows in launch order.
func spawnAndWait(req Requester, wsID uint64, argv []string) (uint64, error) {
	before, err := windowsOn(req, wsID)
	if err != nil {
		return 0, err
	}
	if err := req(action("Spawn", obj{"command": argv}), nil); err != nil {
		return 0, err
	}
	for deadline := time.Now().Add(waitFor); time.Now().Before(deadline); time.Sleep(pollEvery) {
		now, err := windowsOn(req, wsID)
		if err != nil {
			return 0, err
		}
		for _, id := range now {
			if !slices.Contains(before, id) {
				return id, nil
			}
		}
	}
	return 0, nil
}

// windowsOn lists the ids of the windows on a workspace.
func windowsOn(req Requester, wsID uint64) ([]uint64, error) {
	var out struct {
		Windows []struct {
			ID          uint64  `json:"id"`
			WorkspaceID *uint64 `json:"workspace_id"`
		}
	}
	if err := req("Windows", &out); err != nil {
		return nil, err
	}
	var ids []uint64
	for _, w := range out.Windows {
		if w.WorkspaceID != nil && *w.WorkspaceID == wsID {
			ids = append(ids, w.ID)
		}
	}
	return ids, nil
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
