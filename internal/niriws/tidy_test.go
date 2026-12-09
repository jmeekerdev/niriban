package niriws

import (
	"slices"
	"testing"

	"github.com/jmeekerdev/niriban/internal/collect/niri"
)

func ws(id uint64, name string) niri.Workspace {
	w := niri.Workspace{ID: id}
	if name != "" {
		w.Name = &name
	}
	return w
}

func TestTidierClearsTicketWorkspacesOnceTheyEmpty(t *testing.T) {
	var td Tidier
	all := []niri.Workspace{ws(1, "OPS-12"), ws(2, "OPS-13"), ws(3, "notes"), ws(4, "")}
	count := map[uint64]int{1: 0, 2: 2, 3: 1, 4: 1}
	on := func(id uint64) int { return count[id] }

	if got := td.Emptied(all, on); len(got) != 0 {
		t.Fatalf("a freshly opened, still empty ticket workspace was cleared: %v", got)
	}
	count[1], count[3] = 1, 0 // OPS-12's first window arrives; "notes" is not a ticket
	if got := td.Emptied(all, on); len(got) != 0 {
		t.Fatalf("nothing emptied yet: %v", got)
	}
	count[1], count[2] = 0, 0
	if got := td.Emptied(all, on); !slices.Equal(got, []string{"OPS-12", "OPS-13"}) {
		t.Fatalf("emptied %v", got)
	}
	if got := td.Emptied(all, on); len(got) != 0 {
		t.Fatalf("cleared twice: %v", got)
	}
}

func TestTidierForgetsWorkspacesThatAreGone(t *testing.T) {
	var td Tidier
	on := func(uint64) int { return 1 }
	td.Emptied([]niri.Workspace{ws(1, "OPS-12")}, on)
	td.Emptied(nil, on)
	if got := td.Emptied([]niri.Workspace{ws(1, "OPS-12")}, func(uint64) int { return 0 }); len(got) != 0 {
		t.Fatalf("a workspace that went away and came back empty was cleared: %v", got)
	}
}
