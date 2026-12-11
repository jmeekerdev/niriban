// Package wm models a compositor's windows and workspaces and turns their changes into niriban events.
package wm

import (
	"cmp"
	"slices"
)

// Window is what niriban needs to know about a toplevel window. WorkspaceID 0 means none (e.g. a scratchpad).
type Window struct {
	ID          uint64
	AppID       string
	Title       string
	PID         int // 0 when unknown
	WorkspaceID uint64
	Focused     bool
	Floating    bool
}

// Workspace is one workspace; Name is "" when it has none.
type Workspace struct {
	ID       uint64
	Idx      int
	Name     string
	Output   string
	Focused  bool
	Occupied bool // the compositor says it holds a window, even if the window list lags behind
}

// ChangeKind says whether a window appeared or went away.
type ChangeKind int

const (
	Opened ChangeKind = iota
	Closed
)

// Change is a window lifecycle change.
type Change struct {
	Kind   ChangeKind
	Window Window
}

// Tracker holds the latest known windows, workspaces and focused window.
type Tracker struct {
	windows    map[uint64]Window
	workspaces map[uint64]Workspace
	focused    *uint64
	held       *uint64 // last focused window while a layer-shell surface (sidebar, launcher) has the keyboard
	ready      bool
}

// NewTracker returns an empty tracker.
func NewTracker() *Tracker {
	return &Tracker{windows: map[uint64]Window{}, workspaces: map[uint64]Workspace{}}
}

// SetWorkspaces replaces the workspace list.
func (t *Tracker) SetWorkspaces(ws []Workspace) {
	t.workspaces = make(map[uint64]Workspace, len(ws))
	for _, w := range ws {
		t.workspaces[w.ID] = w
	}
}

// FocusWorkspace marks one workspace as the focused one.
func (t *Tracker) FocusWorkspace(id uint64) {
	for k, ws := range t.workspaces {
		ws.Focused = k == id
		t.workspaces[k] = ws
	}
}

// SetWindows replaces the window list, marks the tracker ready and returns what opened or closed.
func (t *Tracker) SetWindows(ws []Window) []Change {
	t.ready = true
	var changes []Change
	next := make(map[uint64]Window, len(ws))
	if t.focused != nil {
		t.held = t.focused
	}
	t.focused = nil
	for _, w := range ws {
		next[w.ID] = w
		if _, known := t.windows[w.ID]; !known {
			changes = append(changes, Change{Opened, w})
		}
		if w.Focused {
			id := w.ID
			t.focused, t.held = &id, nil
		}
	}
	var closed []Change
	for id, w := range t.windows {
		if _, still := next[id]; !still {
			closed = append(closed, Change{Closed, w})
		}
	}
	slices.SortFunc(closed, func(a, b Change) int { return cmp.Compare(a.Window.ID, b.Window.ID) })
	changes = append(changes, closed...)
	t.windows = next
	return changes
}

// Upsert adds or updates one window, returning an Opened change if it is new.
func (t *Tracker) Upsert(w Window) []Change {
	_, known := t.windows[w.ID]
	t.windows[w.ID] = w
	if w.Focused {
		t.SetFocus(&w.ID)
	}
	if !known {
		return []Change{{Opened, w}}
	}
	return nil
}

// Remove drops a window, returning a Closed change if it was known.
func (t *Tracker) Remove(id uint64) []Change {
	w, known := t.windows[id]
	delete(t.windows, id)
	if t.focused != nil && *t.focused == id {
		t.focused = nil
	}
	if t.held != nil && *t.held == id {
		t.held = nil
	}
	if known {
		return []Change{{Closed, w}}
	}
	return nil
}

// SetFocus records the focused window; nil means a non-window surface (or nothing) has the keyboard.
func (t *Tracker) SetFocus(id *uint64) {
	if id == nil {
		if t.focused != nil {
			t.held = t.focused
		}
		t.focused = nil
		return
	}
	t.held = nil
	v := *id
	t.focused = &v
}

// Workspaces lists the known workspaces by id.
func (t *Tracker) Workspaces() []Workspace {
	out := make([]Workspace, 0, len(t.workspaces))
	for _, w := range t.workspaces {
		out = append(out, w)
	}
	slices.SortFunc(out, func(a, b Workspace) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// WindowsOn counts the windows on a workspace.
func (t *Tracker) WindowsOn(id uint64) int {
	n := 0
	for _, w := range t.windows {
		if w.WorkspaceID != 0 && w.WorkspaceID == id {
			n++
		}
	}
	return n
}

// Ready reports whether the initial window list has arrived, so focus is meaningful.
func (t *Tracker) Ready() bool { return t.ready }

// Focus describes the focused window and the workspace it is on.
type Focus struct {
	WindowID      uint64
	AppID         string
	Title         string
	PID           int
	Floating      bool
	WorkspaceID   uint64
	WorkspaceIdx  int
	WorkspaceName string
	Output        string
	Empty         bool // no window has focus; only the workspace fields are set
}

// Focused returns the focused window, else one held on the focused workspace, else that workspace marked Empty, else nil.
func (t *Tracker) Focused() *Focus {
	if id := t.focusedWindow(); id != nil {
		if w, ok := t.windows[*id]; ok {
			f := &Focus{WindowID: w.ID, AppID: w.AppID, Title: w.Title, PID: w.PID, Floating: w.Floating}
			if w.WorkspaceID != 0 {
				f.setWorkspace(t.workspaces[w.WorkspaceID])
				f.WorkspaceID = w.WorkspaceID
			}
			return f
		}
	}
	for _, ws := range t.workspaces {
		if ws.Focused {
			f := &Focus{Empty: true}
			f.setWorkspace(ws)
			return f
		}
	}
	return nil
}

// focusedWindow is the window with focus, or the held one while its workspace is still the focused one.
func (t *Tracker) focusedWindow() *uint64 {
	if t.focused != nil || t.held == nil {
		return t.focused
	}
	if w, ok := t.windows[*t.held]; ok && w.WorkspaceID != 0 && t.workspaces[w.WorkspaceID].Focused {
		return t.held
	}
	return nil
}

func (f *Focus) setWorkspace(ws Workspace) {
	f.WorkspaceID, f.WorkspaceIdx, f.WorkspaceName, f.Output = ws.ID, ws.Idx, ws.Name, ws.Output
}
