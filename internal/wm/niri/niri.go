// Package niri is niriban's backend for the niri compositor, over its JSON IPC socket.
package niri

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/jmeekerdev/niriban/internal/wm"
)

// Requester sends one niri IPC request and decodes the Ok reply into out (may be nil).
type Requester func(req any, out any) error

// Niri talks to one niri instance.
type Niri struct {
	socket string
	req    Requester
}

// FromEnv uses $NIRI_SOCKET.
func FromEnv() (*Niri, error) { return FromEnvFunc(os.Getenv) }

// FromEnvFunc uses NIRI_SOCKET as getenv reports it.
func FromEnvFunc(getenv func(string) string) (*Niri, error) {
	path := getenv("NIRI_SOCKET")
	if path == "" {
		return nil, errors.New("NIRI_SOCKET is not set: run this inside a niri session")
	}
	return At(path), nil
}

// At talks to the niri instance listening on socket.
func At(socket string) *Niri {
	return &Niri{socket: socket, req: func(req, out any) error { return Request(context.Background(), socket, req, out) }}
}

// WithRequester sends control requests through req; for tests.
func WithRequester(req Requester) *Niri { return &Niri{req: req} }

func (n *Niri) Name() string { return "niri" }

// Version asks niri for its version.
func (n *Niri) Version(ctx context.Context) (string, error) {
	var v struct{ Version string }
	if err := Request(ctx, n.socket, "Version", &v); err != nil {
		return "", err
	}
	return v.Version, nil
}

// Events opens niri's event stream.
func (n *Niri) Events(ctx context.Context) (wm.Stream, error) {
	s, err := OpenStream(ctx, n.socket)
	if err != nil {
		return nil, err
	}
	return stream{s}, nil
}

type stream struct{ *Stream }

func (s stream) Next() (wm.Update, error) {
	b, err := s.Stream.Next()
	if err != nil {
		return nil, err
	}
	line := append([]byte(nil), b...)
	return func(t *wm.Tracker) ([]wm.Change, error) { return Apply(t, line) }, nil
}

type window struct {
	ID          uint64  `json:"id"`
	Title       *string `json:"title"`
	AppID       *string `json:"app_id"`
	PID         *int    `json:"pid"`
	WorkspaceID *uint64 `json:"workspace_id"`
	IsFocused   bool    `json:"is_focused"`
	IsFloating  bool    `json:"is_floating"`
}

func (w window) generic() wm.Window {
	g := wm.Window{ID: w.ID, AppID: deref(w.AppID), Title: deref(w.Title), Focused: w.IsFocused, Floating: w.IsFloating}
	if w.PID != nil {
		g.PID = *w.PID
	}
	if w.WorkspaceID != nil {
		g.WorkspaceID = *w.WorkspaceID
	}
	return g
}

type workspace struct {
	ID           uint64  `json:"id"`
	Idx          int     `json:"idx"`
	Name         *string `json:"name"`
	Output       *string `json:"output"`
	IsFocused    bool    `json:"is_focused"`
	ActiveWindow *uint64 `json:"active_window_id"`
}

func (w workspace) generic() wm.Workspace {
	return wm.Workspace{ID: w.ID, Idx: w.Idx, Name: deref(w.Name), Output: deref(w.Output), Focused: w.IsFocused, Occupied: w.ActiveWindow != nil}
}

type message struct {
	WorkspacesChanged *struct {
		Workspaces []workspace `json:"workspaces"`
	} `json:"WorkspacesChanged"`
	WindowsChanged *struct {
		Windows []window `json:"windows"`
	} `json:"WindowsChanged"`
	WindowOpenedOrChanged *struct {
		Window window `json:"window"`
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

// Apply updates t from one event-stream line and returns window lifecycle changes.
func Apply(t *wm.Tracker, line []byte) ([]wm.Change, error) {
	var m message
	if err := json.Unmarshal(line, &m); err != nil {
		return nil, fmt.Errorf("niri event: %w", err)
	}
	switch {
	case m.WorkspacesChanged != nil:
		ws := make([]wm.Workspace, len(m.WorkspacesChanged.Workspaces))
		for i, w := range m.WorkspacesChanged.Workspaces {
			ws[i] = w.generic()
		}
		t.SetWorkspaces(ws)
	case m.WindowsChanged != nil:
		ws := make([]wm.Window, len(m.WindowsChanged.Windows))
		for i, w := range m.WindowsChanged.Windows {
			ws[i] = w.generic()
		}
		return t.SetWindows(ws), nil
	case m.WindowOpenedOrChanged != nil:
		return t.Upsert(m.WindowOpenedOrChanged.Window.generic()), nil
	case m.WindowClosed != nil:
		return t.Remove(m.WindowClosed.ID), nil
	case m.WindowFocusChanged != nil:
		t.SetFocus(m.WindowFocusChanged.ID)
	case m.WorkspaceActivated != nil && m.WorkspaceActivated.Focused:
		t.FocusWorkspace(m.WorkspaceActivated.ID)
	}
	return nil, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
