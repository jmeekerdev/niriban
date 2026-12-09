// Package niriws gives a ticket its own named Niri workspace, through `niri msg`.
package niriws

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
)

// Runner runs niri with args and returns its stdout.
type Runner func(args ...string) ([]byte, error)

// Niri runs the niri binary on PATH.
func Niri(args ...string) ([]byte, error) {
	out, err := exec.Command("niri", args...).Output()
	var ee *exec.ExitError
	if errors.As(err, &ee) && len(ee.Stderr) > 0 {
		return out, fmt.Errorf("niri %v: %s", args, ee.Stderr)
	}
	return out, err
}

type workspace struct {
	Idx          int     `json:"idx"`
	Name         *string `json:"name"`
	Output       *string `json:"output"`
	IsFocused    bool    `json:"is_focused"`
	ActiveWindow *uint64 `json:"active_window_id"`
}

// Open focuses the workspace named key, or names the focused output's empty workspace after it,
// focuses it and spawns launch there.
func Open(niri Runner, key string, launch [][]string) error {
	ws, err := list(niri)
	if err != nil {
		return err
	}
	if named(ws, key) == nil {
		idx, err := emptyOnFocusedOutput(ws)
		if err != nil {
			return err
		}
		if _, err := niri("msg", "action", "set-workspace-name", "--workspace", strconv.Itoa(idx), key); err != nil {
			return err
		}
	} else {
		launch = nil
	}
	if _, err := niri("msg", "action", "focus-workspace", key); err != nil {
		return err
	}
	for _, argv := range launch {
		if _, err := niri(append([]string{"msg", "action", "spawn", "--"}, argv...)...); err != nil {
			return err
		}
	}
	return nil
}

// Close drops the workspace's name; Niri removes it once it is empty.
func Close(niri Runner, key string) error {
	ws, err := list(niri)
	if err != nil {
		return err
	}
	if named(ws, key) == nil {
		return fmt.Errorf("no workspace named %s", key)
	}
	_, err = niri("msg", "action", "unset-workspace-name", "--workspace", key)
	return err
}

func list(niri Runner) ([]workspace, error) {
	out, err := niri("msg", "-j", "workspaces")
	if err != nil {
		return nil, err
	}
	var ws []workspace
	if err := json.Unmarshal(out, &ws); err != nil {
		return nil, fmt.Errorf("niri workspaces: %w", err)
	}
	return ws, nil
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
