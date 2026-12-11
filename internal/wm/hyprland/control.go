package hyprland

import (
	"context"
	"fmt"
	"strings"

	"github.com/jmeekerdev/niriban/internal/wm"
)

// Workspaces lists Hyprland's workspaces, leaving out special ones.
func (h *Hyprland) Workspaces() ([]wm.Workspace, error) {
	ws, _, err := h.snapshot(context.Background())
	return ws, err
}

// WindowsOn lists the ids of the windows on ws.
func (h *Hyprland) WindowsOn(ws wm.Workspace) ([]uint64, error) {
	_, wins, err := h.snapshot(context.Background())
	var ids []uint64
	for _, w := range wins {
		if w.WorkspaceID == ws.ID {
			ids = append(ids, w.ID)
		}
	}
	return ids, err
}

// Claim switches to a new workspace named key, which Hyprland creates on the focused monitor.
func (h *Hyprland) Claim(key string, _ []wm.Workspace) (wm.Workspace, error) {
	if err := h.Focus(key); err != nil {
		return wm.Workspace{}, err
	}
	ws, err := h.Workspaces()
	for _, w := range ws {
		if w.Name == key {
			return w, nil
		}
	}
	if err == nil {
		err = fmt.Errorf("hyprland did not create workspace %s", key)
	}
	return wm.Workspace{}, err
}

// Focus switches to the workspace named key.
func (h *Hyprland) Focus(key string) error {
	return h.dispatch("workspace name:"+key, "hl.dsp.focus({workspace = "+luaString("name:"+key)+"})")
}

// Spawn runs argv with a rule that opens its window on ws, wherever focus has moved since.
func (h *Hyprland) Spawn(ws wm.Workspace, argv []string) error {
	cmd := wm.ShellQuote(argv)
	return h.dispatch("exec [workspace name:"+ws.Name+" silent] "+cmd,
		"hl.dsp.exec_cmd("+luaString(cmd)+", {workspace = "+luaString("name:"+ws.Name+" silent")+"})")
}

// Release renames the workspace to the lowest free number; Hyprland removes empty workspaces by itself.
func (h *Hyprland) Release(key string) error {
	ws, err := h.Workspaces()
	if err != nil {
		return err
	}
	for _, w := range ws {
		if w.Name == key {
			to := wm.FreeNumber(ws)
			return h.dispatch(fmt.Sprintf("renameworkspace %d %s", int64(w.ID), to),
				"hl.dsp.workspace.rename({workspace = "+luaString("name:"+key)+", name = "+luaString(to)+"})")
		}
	}
	return fmt.Errorf("no workspace named %s", key)
}

// KeepsEmptyNamed: Hyprland drops an empty workspace once it loses focus.
func (h *Hyprland) KeepsEmptyNamed() bool { return false }

// luaString quotes s as a Lua string literal, escaping by byte so any text survives.
func luaString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c == '"' || c == '\\' || c == 0x7f {
			fmt.Fprintf(&b, "\\%03d", c)
			continue
		}
		b.WriteByte(c)
	}
	b.WriteByte('"')
	return b.String()
}
