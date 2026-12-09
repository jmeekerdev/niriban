package worklog

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/jira"
)

// fakeJira keeps worklogs per issue and records writes.
type fakeJira struct {
	logs   map[string][]jira.Worklog
	writes []string
	next   int
}

func (f *fakeJira) Me() (string, error) { return "me", nil }
func (f *fakeJira) Search(q string) ([]jira.Issue, error) {
	if q == "NOPE-1" {
		return []jira.Issue{}, nil
	}
	return []jira.Issue{{Key: q, Summary: "Summary of " + q}}, nil
}
func (f *fakeJira) Worklogs(key string, from, to time.Time) ([]jira.Worklog, error) {
	if key == "DOWN-1" {
		return nil, errors.New("jira: 503")
	}
	var out []jira.Worklog
	for _, w := range f.logs[key] {
		if !w.Started.Before(from) && w.Started.Before(to) {
			out = append(out, w)
		}
	}
	return out, nil
}
func (f *fakeJira) AddWorklog(key string, w jira.Worklog) (string, error) {
	f.next++
	w.ID, w.Author = fmt.Sprint(f.next), "me"
	f.logs[key] = append(f.logs[key], w)
	f.writes = append(f.writes, fmt.Sprintf("add %s %v %s", key, w.D, w.Day))
	return w.ID, nil
}
func (f *fakeJira) UpdateWorklog(key string, w jira.Worklog) error {
	f.writes = append(f.writes, fmt.Sprintf("update %s %s %v %q", key, w.ID, w.D, w.Comment))
	return nil
}
func (f *fakeJira) DeleteWorklog(key, id string) error {
	f.writes = append(f.writes, "delete "+key+" "+id)
	return nil
}

var (
	day0 = time.Date(2026, 12, 8, 0, 0, 0, 0, time.Local)
	day1 = day0.AddDate(0, 0, 1)
)

func existing() *fakeJira {
	return &fakeJira{logs: map[string][]jira.Worklog{
		"OPS-7": {
			{ID: "50", Author: "me", Started: t0, D: time.Hour, Comment: "edited by hand", Day: "2026-12-08"},
			{ID: "51", Author: "me", Started: t0.Add(4 * time.Hour), D: 30 * time.Minute},            // logged in Jira itself
			{ID: "52", Author: "someone", Started: t0, D: 2 * time.Hour, Day: "2026-12-08"},          // a colleague's niriban
			{ID: "53", Author: "me", Started: t0.AddDate(0, 0, -1), D: time.Hour, Day: "2026-12-07"}, // another day
		},
	}}
}

func TestReviewShowsWhatIsAlreadyLogged(t *testing.T) {
	day := Day{Unticketed: 40 * time.Minute, Entries: []Entry{
		{Key: "OPS-7", Started: t0, Measured: 98 * time.Minute, D: 105 * time.Minute, Comment: "Terminal: backups"},
		{Key: "WEB-3", Started: t0, Measured: 20 * time.Minute, D: 15 * time.Minute, Comment: "Terminal: web"},
		{Key: "NOPE-1", Started: t0, Measured: 20 * time.Minute, D: 15 * time.Minute},
		{Key: "DOWN-1", Started: t0, Measured: 20 * time.Minute, D: 15 * time.Minute},
	}}
	r := NewReview(existing(), day0, day1, day)
	if r.Date != "2026-12-08" || r.UnticketedSec != 2400 || len(r.Entries) != 4 {
		t.Fatalf("review %+v", r)
	}
	ops := r.Entries[0]
	if ops.Summary != "Summary of OPS-7" || ops.Seconds != 6300 || ops.MeasuredSec != 5880 || ops.OtherSec != 1800 {
		t.Errorf("OPS-7 %+v", ops)
	}
	if ops.Logged == nil || ops.Logged.ID != "50" || ops.Logged.Seconds != 3600 || ops.Comment != "edited by hand" {
		t.Errorf("a logged entry keeps its reviewed comment: %+v %+v", ops, ops.Logged)
	}
	if web := r.Entries[1]; web.Logged != nil || web.Comment != "Terminal: web" || web.Error != "" {
		t.Errorf("WEB-3 %+v", web)
	}
	if r.Entries[2].Error != "no such ticket" || !strings.Contains(r.Entries[3].Error, "503") {
		t.Errorf("errors %q %q", r.Entries[2].Error, r.Entries[3].Error)
	}
}

func TestPostCreatesUpdatesDeletesOncePerDay(t *testing.T) {
	f := existing()
	f.logs["WEB-3"] = []jira.Worklog{{ID: "60", Author: "me", Started: t0, D: 15 * time.Minute, Comment: "same", Day: "2026-12-08"}}
	f.logs["OLD-2"] = []jira.Worklog{{ID: "70", Author: "me", Started: t0, D: 15 * time.Minute, Day: "2026-12-08"}}
	got := Post(f, day0, day1, []Want{
		{Key: "OPS-7", Started: t0, Seconds: 6300, Comment: "backups"},
		{Key: "WEB-3", Started: t0, Seconds: 900, Comment: "same"},
		{Key: "OLD-2", Started: t0, Seconds: 0},
		{Key: "NEW-1", Started: t0.Add(time.Hour), Seconds: 1800, Comment: "new"},
		{Key: "NONE-1", Started: t0, Seconds: 0},
		{Key: "BAD-1", Started: t0.AddDate(0, 0, 1), Seconds: 900},
		{Key: "odd", Started: t0, Seconds: 900},
		{Key: "SHORT-1", Started: t0, Seconds: 30},
	})
	actions := make([]string, len(got))
	for i, r := range got {
		actions[i] = r.Key + ":" + r.Action
		if r.Error != "" {
			actions[i] += "!"
		}
	}
	want := "OPS-7:updated WEB-3:unchanged OLD-2:deleted NEW-1:created NONE-1:skipped BAD-1:! odd:! SHORT-1:!"
	if strings.Join(actions, " ") != want {
		t.Errorf("actions %s\nwant    %s", strings.Join(actions, " "), want)
	}
	writes := `update OPS-7 50 1h45m0s "backups"|delete OLD-2 70|add NEW-1 30m0s 2026-12-08`
	if strings.Join(f.writes, "|") != writes {
		t.Errorf("writes %s", strings.Join(f.writes, "|"))
	}
	if got[3].ID != "1" || got[0].ID != "50" {
		t.Errorf("ids %+v", got)
	}

	f.writes = nil
	again := Post(f, day0, day1, []Want{{Key: "NEW-1", Started: t0.Add(time.Hour), Seconds: 1800, Comment: "new"}})
	if again[0].Action != "unchanged" || len(f.writes) != 0 {
		t.Errorf("posting twice writes once: %+v %v", again, f.writes)
	}
}
