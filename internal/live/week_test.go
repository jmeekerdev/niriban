package live

import (
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/report"
)

func TestWeekDaysRunMondayToToday(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.Local) // a Thursday
	days, err := WeekDays("", now)
	if err != nil || len(days) != 4 || days[0] != "2026-12-07" || days[3] != "2026-12-10" {
		t.Fatalf("this week: %v %v", days, err)
	}
	days, err = WeekDays("2026-12-06", now) // a Sunday ends the week before
	if err != nil || len(days) != 7 || days[0] != "2026-11-30" || days[6] != "2026-12-06" {
		t.Fatalf("last week: %v %v", days, err)
	}
	if _, err := WeekDays("2026-12-14", now); err == nil {
		t.Error("future week accepted")
	}
	if _, err := WeekDays("nope", now); err == nil {
		t.Error("bad date accepted")
	}
}

func TestWeeklyTotalsDaysAndTasks(t *testing.T) {
	at := func(day, startMin, endMin int, label, task string, meeting bool) attrib.Segment {
		d := time.Date(2026, 12, 7+day, 9, 0, 0, 0, time.Local)
		return attrib.Segment{Start: d.Add(time.Duration(startMin) * time.Minute), End: d.Add(time.Duration(endMin) * time.Minute),
			Context: attrib.Context{Label: label, Task: task, Meeting: meeting}}
	}
	w := Weekly([]string{"2026-12-07", "2026-12-08"}, [][]attrib.Segment{
		{at(0, 0, 60, "Jira OPS-1", "OPS-1", false), at(0, 60, 90, "Meeting", "", true)},
		{at(1, 0, 30, "Jira OPS-1", "OPS-1", false), at(1, 30, 45, report.PeopleLabel, "", false)},
	}, 0)
	if w.From != "2026-12-07" || len(w.Days) != 2 || w.Days[1].Day != "2026-12-08" || w.Days[1].PeopleSec != 900 {
		t.Fatalf("days: %+v", w)
	}
	if w.TrackedSec != 135*60 || w.MeetingSec != 1800 || w.PeopleSec != 900 || w.FocusSec != 90*60 {
		t.Fatalf("totals: %+v", w.Today)
	}
	if w.Tasks[0] != (Total{"OPS-1", 5400}) {
		t.Fatalf("tasks: %+v", w.Tasks)
	}
}
