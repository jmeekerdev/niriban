package worklog

import (
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

var t0 = time.Date(2026, 12, 8, 9, 0, 0, 0, time.Local)

func seg(startMin, endMin int, label, task string) attrib.Segment {
	return attrib.Segment{Start: t0.Add(time.Duration(startMin) * time.Minute), End: t0.Add(time.Duration(endMin) * time.Minute),
		Context: attrib.Context{Label: label, Task: task}}
}

func TestDraftGroupsTicketTimeAndRounds(t *testing.T) {
	segs := []attrib.Segment{
		seg(0, 30, "Terminal: niriban", ""),
		seg(30, 70, "Jira OPS-7", "OPS-7"),
		seg(70, 120, "Terminal: backups", "OPS-7"),
		seg(120, 128, "Web: docs.example.org", "OPS-7"),
		seg(130, 136, "Terminal: web", "WEB-3"),
		seg(140, 150, "Lunch", "lunch"),
	}
	got := Draft(segs, 15*time.Minute)
	if len(got.Entries) != 2 {
		t.Fatalf("entries %+v", got.Entries)
	}
	ops := got.Entries[0]
	if ops.Key != "OPS-7" || !ops.Started.Equal(t0.Add(30*time.Minute)) || ops.Measured != 98*time.Minute || ops.D != 105*time.Minute {
		t.Errorf("OPS-7 %+v", ops)
	}
	if ops.Comment != "Terminal: backups; Web: docs.example.org" {
		t.Errorf("comment %q", ops.Comment)
	}
	if web := got.Entries[1]; web.Key != "WEB-3" || web.D != 0 || web.Measured != 6*time.Minute {
		t.Errorf("WEB-3 under half a step rounds to nothing: %+v", web)
	}
	if got.Unticketed != 40*time.Minute || got.Step != 15*time.Minute {
		t.Errorf("unticketed %v", got.Unticketed)
	}
}

func TestRoundToNearestStep(t *testing.T) {
	for _, c := range []struct{ in, want time.Duration }{
		{7 * time.Minute, 0}, {7*time.Minute + 30*time.Second, 15 * time.Minute},
		{22 * time.Minute, 15 * time.Minute}, {23 * time.Minute, 30 * time.Minute}, {2 * time.Hour, 2 * time.Hour},
	} {
		if got := Round(c.in, 15*time.Minute); got != c.want {
			t.Errorf("Round(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestCommentKeepsTopThreeLabels(t *testing.T) {
	segs := []attrib.Segment{
		seg(0, 5, "A", "OPS-1"), seg(5, 15, "B", "OPS-1"), seg(15, 30, "C", "OPS-1"),
		seg(30, 50, "D", "OPS-1"), seg(50, 52, "B", "OPS-1"),
	}
	if got := Draft(segs, 15*time.Minute).Entries[0].Comment; got != "D; C; B" {
		t.Errorf("comment %q", got)
	}
}
