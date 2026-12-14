package live

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/report"
	"github.com/jmeekerdev/niriban/internal/store"
)

func TestMonthDaysRunFromTheFirstToToday(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.Local)
	cases := []struct {
		arg, first, last string
		n                int
	}{
		{"", "2026-12-01", "2026-12-10", 10},
		{"2026-12", "2026-12-01", "2026-12-10", 10},
		{"2026-11", "2026-11-01", "2026-11-30", 30},
		{"2024-02", "2024-02-01", "2024-02-29", 29},
	}
	for _, c := range cases {
		days, err := MonthDays(c.arg, now)
		if err != nil || len(days) != c.n || days[0] != c.first || days[len(days)-1] != c.last {
			t.Errorf("MonthDays(%q) = %v %v", c.arg, days, err)
		}
	}
	for _, bad := range []string{"2027-01", "2026-13", "2026-12-01", "nope"} {
		if _, err := MonthDays(bad, now); err == nil {
			t.Errorf("MonthDays(%q) accepted", bad)
		}
	}
}

func TestMonthlyKeepsEachDaysTopItems(t *testing.T) {
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	var segs []attrib.Segment
	for _, s := range []struct {
		min         int
		label, task string
		meeting     bool
	}{
		{90, "Web: wiki", "", false}, {60, "Jira OPS-1", "OPS-1", false}, {30, "Meeting: Sync", "", true},
		{20, "Terminal: a", "OPS-2", false}, {2, "Slack", "", false},
	} {
		end := at.Add(time.Duration(s.min) * time.Minute)
		segs = append(segs, attrib.Segment{Start: at, End: end, Context: attrib.Context{Label: s.label, Task: s.task, Meeting: s.meeting}})
		at = end
	}
	m := Monthly([]string{"2026-12-01", "2026-12-02"}, [][]attrib.Segment{segs, nil}, 10*time.Minute)
	if m.Month != "2026-12" || len(m.Days) != 2 {
		t.Fatalf("month: %+v", m)
	}
	d := m.Days[0]
	if d.Day != "2026-12-01" || d.TrackedSec != 202*60 || d.MeetingSec != 1800 {
		t.Fatalf("totals: %+v", d)
	}
	if len(d.Contexts) != 3 || d.Contexts[0] != (Total{"Web: wiki", 5400}) || d.Contexts[2].Name != "Meeting: Sync" {
		t.Fatalf("contexts: %+v", d.Contexts)
	}
	if len(d.Tasks) != 2 || d.Tasks[0] != (Total{"OPS-1", 3600}) {
		t.Fatalf("tasks should leave out %s: %+v", report.Unassigned, d.Tasks)
	}
	if e := m.Days[1]; e.TrackedSec != 0 || e.Contexts == nil || e.Tasks == nil {
		t.Fatalf("empty day should have empty lists: %+v", e)
	}
}

func TestLoadMonthReadsTheStore(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	from := time.Date(2026, 11, 5, 9, 0, 0, 0, time.Local)
	err = st.Insert(context.Background(), event.Event{TS: from.AddDate(0, 0, 3), Source: "manual", Kind: "entry", Data: map[string]any{
		"label": "Vendor call", "task": "", "meeting": true, "from_ms": from.UnixMilli(), "to_ms": from.Add(time.Hour).UnixMilli()}})
	if err != nil {
		t.Fatal(err)
	}
	opt, err := attrib.NewOptions(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	m, err := LoadMonth(context.Background(), st, "2026-11", from.AddDate(0, 1, 0), opt, 0)
	if err != nil || len(m.Days) != 30 || m.Days[4].MeetingSec != 3600 || m.Days[5].TrackedSec != 0 {
		t.Fatalf("%v %+v", err, m.Days)
	}
}
