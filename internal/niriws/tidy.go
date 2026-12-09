package niriws

import (
	"regexp"
	"slices"

	"github.com/jmeekerdev/niriban/internal/collect/niri"
)

var ticketKey = regexp.MustCompile(`^[A-Z][A-Z0-9_]+-[1-9][0-9]*$`)

// IsTicket reports whether a workspace name is a ticket key, as `jira open` names them.
func IsTicket(name string) bool { return ticketKey.MatchString(name) }

// Tidier finds ticket workspaces that held windows and are now empty; Niri keeps named workspaces forever otherwise.
type Tidier struct{ held map[uint64]bool }

// Emptied returns the names of ticket workspaces that have just lost their last window.
func (t *Tidier) Emptied(workspaces []niri.Workspace, windowsOn func(id uint64) int) []string {
	if t.held == nil {
		t.held = map[uint64]bool{}
	}
	var out []string
	live := map[uint64]bool{}
	for _, w := range workspaces {
		if w.Name == nil || !IsTicket(*w.Name) {
			continue
		}
		live[w.ID] = true
		switch {
		case windowsOn(w.ID) > 0:
			t.held[w.ID] = true
		case t.held[w.ID]: // a new workspace is empty until its launch commands' windows arrive
			delete(t.held, w.ID)
			out = append(out, *w.Name)
		}
	}
	for id := range t.held {
		if !live[id] {
			delete(t.held, id)
		}
	}
	slices.Sort(out)
	return out
}
