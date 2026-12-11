// Package niri tracks Niri's window/workspace state from its IPC event stream and emits focus events.
package niri

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
)

// Window mirrors the fields niriban uses from Niri's Window object.
type Window struct {
	ID          uint64  `json:"id"`
	Title       *string `json:"title"`
	AppID       *string `json:"app_id"`
	PID         *int    `json:"pid"`
	WorkspaceID *uint64 `json:"workspace_id"`
	IsFocused   bool    `json:"is_focused"`
	IsFloating  bool    `json:"is_floating"`
}

// Workspace mirrors the fields niriban uses from Niri's Workspace object.
type Workspace struct {
	ID        uint64  `json:"id"`
	Idx       int     `json:"idx"`
	Name      *string `json:"name"`
	Output    *string `json:"output"`
	IsActive  bool    `json:"is_active"`
	IsFocused bool    `json:"is_focused"`
}

type message struct {
	WorkspacesChanged *struct {
		Workspaces []Workspace `json:"workspaces"`
	} `json:"WorkspacesChanged"`
	WindowsChanged *struct {
		Windows []Window `json:"windows"`
	} `json:"WindowsChanged"`
	WindowOpenedOrChanged *struct {
		Window Window `json:"window"`
	} `json:"WindowOpenedOrChanged"`
	WindowClosed *struct {
		ID uint64 `json:"id"`
	} `json:"WindowClosed"`
	WindowFocusChanged *struct {
		ID *uint64 `json:"id"`
	} `json:"WindowFocusChanged"`
	WorkspaceActivated *struct {
		ID      uint64 `json:"id"`
		Focused bool   `json:"focused"`
	} `json:"WorkspaceActivated"`
}

// ChangeKind says whether a window appeared or went away.
type ChangeKind int

const (
	Opened ChangeKind = iota
	Closed
)

// Change is a window lifecycle change produced by Apply.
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

// Apply updates state from one event-stream line and returns window lifecycle changes.
func (t *Tracker) Apply(line []byte) ([]Change, error) {
	var m message
	if err := json.Unmarshal(line, &m); err != nil {
		return nil, fmt.Errorf("niri event: %w", err)
	}
	switch {
	case m.WorkspacesChanged != nil:
		t.workspaces = map[uint64]Workspace{}
		for _, ws := range m.WorkspacesChanged.Workspaces {
			t.workspaces[ws.ID] = ws
		}
	case m.WindowsChanged != nil:
		t.ready = true
		return t.replaceWindows(m.WindowsChanged.Windows), nil
	case m.WindowOpenedOrChanged != nil:
		w := m.WindowOpenedOrChanged.Window
		_, known := t.windows[w.ID]
		t.windows[w.ID] = w
		if w.IsFocused {
			t.setFocus(&w.ID)
		}
		if !known {
			return []Change{{Opened, w}}, nil
		}
	case m.WindowClosed != nil:
		id := m.WindowClosed.ID
		w, known := t.windows[id]
		delete(t.windows, id)
		if t.focused != nil && *t.focused == id {
			t.focused = nil
		}
		if t.held != nil && *t.held == id {
			t.held = nil
		}
		if known {
			return []Change{{Closed, w}}, nil
		}
	case m.WindowFocusChanged != nil:
		t.setFocus(m.WindowFocusChanged.ID)
	case m.WorkspaceActivated != nil && m.WorkspaceActivated.Focused:
		for id, ws := range t.workspaces {
			ws.IsFocused = id == m.WorkspaceActivated.ID
			t.workspaces[id] = ws
		}
	}
	return nil, nil
}

func (t *Tracker) replaceWindows(ws []Window) []Change {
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
		if w.IsFocused {
			id := w.ID
			t.focused, t.held = &id, nil
		}
	}
	for id, w := range t.windows {
		if _, still := next[id]; !still {
			changes = append(changes, Change{Closed, w})
		}
	}
	t.windows = next
	return changes
}

func (t *Tracker) setFocus(id *uint64) {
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
		if w.WorkspaceID != nil && *w.WorkspaceID == id {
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
			f := &Focus{WindowID: w.ID, AppID: deref(w.AppID), Title: deref(w.Title), Floating: w.IsFloating}
			if w.PID != nil {
				f.PID = *w.PID
			}
			if w.WorkspaceID != nil {
				f.setWorkspace(t.workspaces[*w.WorkspaceID])
				f.WorkspaceID = *w.WorkspaceID
			}
			return f
		}
	}
	for _, ws := range t.workspaces {
		if ws.IsFocused {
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
	if w, ok := t.windows[*t.held]; ok && w.WorkspaceID != nil && t.workspaces[*w.WorkspaceID].IsFocused {
		return t.held
	}
	return nil
}

func (f *Focus) setWorkspace(ws Workspace) {
	f.WorkspaceID, f.WorkspaceIdx, f.WorkspaceName, f.Output = ws.ID, ws.Idx, deref(ws.Name), deref(ws.Output)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
