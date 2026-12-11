// Package ticketws gives a ticket its own named workspace and opens the ticket's windows there.
package ticketws

import (
	"fmt"
	"slices"
	"time"

	"github.com/jmeekerdev/niriban/internal/wm"
)

// Launched maps each launch command, by LaunchKey, to the window it opened.
type Launched map[string]uint64

// LaunchKey identifies a launch command by position and argv, so editing the launch list forgets old windows.
func LaunchKey(i int, argv []string) string { return fmt.Sprintf("%d %q", i, argv) }

// Open focuses the workspace named key, or has the compositor make one.
// An empty workspace gets every launch command; one in use gets only those whose window, recorded in had,
// has closed. It returns the windows the ticket's launch commands now have.
func Open(c wm.Control, key string, launch [][]string, had Launched) (Launched, error) {
	ws, err := c.Workspaces()
	if err != nil {
		return nil, err
	}
	w := named(ws, key)
	if w == nil {
		claimed, err := c.Claim(key, ws)
		if err != nil {
			return nil, err
		}
		w = &claimed
	}
	on, err := c.WindowsOn(*w)
	if err != nil {
		return nil, err
	}
	if err := c.Focus(key); err != nil {
		return nil, err
	}
	inUse := len(on) > 0 || w.Occupied
	got := Launched{}
	for i, argv := range launch {
		k := LaunchKey(i, argv)
		if id, ok := had[k]; inUse && (!ok || slices.Contains(on, id)) {
			if ok {
				got[k] = id
			}
			continue
		}
		id, err := spawnAndWait(c, *w, argv)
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
func spawnAndWait(c wm.Control, ws wm.Workspace, argv []string) (uint64, error) {
	before, err := c.WindowsOn(ws)
	if err != nil {
		return 0, err
	}
	if err := c.Spawn(ws, argv); err != nil {
		return 0, err
	}
	for deadline := time.Now().Add(waitFor); time.Now().Before(deadline); time.Sleep(pollEvery) {
		now, err := c.WindowsOn(ws)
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

// Close drops the ticket's name from its workspace.
func Close(c wm.Control, key string) error {
	ws, err := c.Workspaces()
	if err != nil {
		return err
	}
	if named(ws, key) == nil {
		return fmt.Errorf("no workspace named %s", key)
	}
	return c.Release(key)
}

func named(ws []wm.Workspace, name string) *wm.Workspace {
	for i := range ws {
		if ws[i].Name == name {
			return &ws[i]
		}
	}
	return nil
}
