package wm

import "context"

// Update applies one compositor message to the tracker and returns the window lifecycle changes it caused.
type Update func(*Tracker) ([]Change, error)

// Stream is a live connection to a compositor's event stream.
type Stream interface {
	Next() (Update, error) // blocks; an error ends the stream
	Close() error
}

// Compositor is one supported Wayland compositor: niri, sway or Hyprland.
type Compositor interface {
	Name() string
	Version(ctx context.Context) (string, error)
	Events(ctx context.Context) (Stream, error)
	Control
}

// Control is what ticket workspaces need from the compositor.
type Control interface {
	Workspaces() ([]Workspace, error)
	WindowsOn(ws Workspace) ([]uint64, error)
	// Claim makes a workspace named key, which does not exist yet, and returns it.
	Claim(key string, all []Workspace) (Workspace, error)
	Focus(key string) error
	// Spawn runs argv so that its window opens on ws.
	Spawn(ws Workspace, argv []string) error
	// Release drops the ticket name from the workspace.
	Release(key string) error
	// KeepsEmptyNamed is true when a named workspace outlives its last window, so tickets need tidying.
	KeepsEmptyNamed() bool
}
