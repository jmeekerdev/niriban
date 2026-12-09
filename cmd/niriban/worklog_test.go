package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/jira"
	"github.com/jmeekerdev/niriban/internal/worklog"
)

type fakeWorklogs struct{ added []string }

func (f *fakeWorklogs) Me() (string, error) { return "me", nil }
func (f *fakeWorklogs) Search(q string) ([]jira.Issue, error) {
	return []jira.Issue{{Key: q, Summary: "Rotate backups"}}, nil
}
func (f *fakeWorklogs) Worklogs(string, time.Time, time.Time) ([]jira.Worklog, error) {
	return nil, nil
}
func (f *fakeWorklogs) AddWorklog(key string, w jira.Worklog) (string, error) {
	f.added = append(f.added, key+" "+w.Started.Format("2006-01-02 15:04")+" "+w.D.String()+" "+w.Comment)
	return "9", nil
}
func (f *fakeWorklogs) UpdateWorklog(string, jira.Worklog) error { return nil }
func (f *fakeWorklogs) DeleteWorklog(string, string) error       { return nil }

var wlDay = time.Date(2026, 12, 8, 0, 0, 0, 0, time.Local)

func worklogEnv(in string) (*worklogDeps, *fakeWorklogs, *bytes.Buffer) {
	api, out := &fakeWorklogs{}, &bytes.Buffer{}
	at := func(h, m int) time.Time { return wlDay.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute) }
	segs := []attrib.Segment{
		{Start: at(9, 0), End: at(10, 0), Context: attrib.Context{Label: "Terminal: backups", Task: "OPS-7"}},
		{Start: at(10, 0), End: at(10, 20), Context: attrib.Context{Label: "Slack: #ops"}},
	}
	d := &worklogDeps{enabled: true, step: 15 * time.Minute, in: strings.NewReader(in), out: out,
		api: func() (worklog.Remote, error) { return api, nil },
		day: func(date string) (time.Time, []attrib.Segment, error) {
			if date != "2026-12-08" && date != "" {
				return wlDay, nil, nil
			}
			return wlDay, segs, nil
		}}
	return d, api, out
}

func TestWorklogDraftJSON(t *testing.T) {
	d, _, out := worklogEnv("")
	if err := worklogRun(d, []string{"-json", "-date", "2026-12-08"}); err != nil {
		t.Fatal(err)
	}
	var r worklog.Review
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if r.Date != "2026-12-08" || len(r.Entries) != 1 || r.Entries[0].Seconds != 3600 || r.Entries[0].Summary != "Rotate backups" || r.UnticketedSec != 1200 || r.StepSec != 900 {
		t.Fatalf("review %+v", r)
	}
}

func TestWorklogDraftText(t *testing.T) {
	d, _, out := worklogEnv("")
	if err := worklogRun(d, nil); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"OPS-7", "1h00m", "Rotate backups", "Terminal: backups", "not on a ticket: 20m"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestWorklogPostReadsTheDraftShape(t *testing.T) {
	d, api, out := worklogEnv(`{"date":"2026-12-08","entries":[{"key":"OPS-7","started":"2026-12-08T09:00:00` + wlDay.Format("-07:00") +
		`","seconds":3600,"comment":"backups","logged":null}]}`)
	if err := worklogRun(d, []string{"post"}); err != nil {
		t.Fatal(err)
	}
	if len(api.added) != 1 || api.added[0] != "OPS-7 2026-12-08 09:00 1h0m0s backups" {
		t.Fatalf("added %q", api.added)
	}
	var res []worklog.Result
	if json.Unmarshal(out.Bytes(), &res) != nil || res[0].Action != "created" || res[0].ID != "9" {
		t.Fatalf("out %s", out)
	}
}

func TestWorklogPostFailsWhenAnyEntryFails(t *testing.T) {
	d, _, out := worklogEnv(`{"date":"2026-12-08","entries":[{"key":"nope","started":"2026-12-08T09:00:00Z","seconds":60}]}`)
	if err := worklogRun(d, []string{"post"}); err == nil || !strings.Contains(out.String(), "not a ticket key") {
		t.Fatalf("err %v out %s", err, out)
	}
	d, _, _ = worklogEnv(`{"entries":[]}`)
	if err := worklogRun(d, []string{"post"}); err == nil {
		t.Fatal("a post without a date was accepted")
	}
}

func TestWorklogNeedsJira(t *testing.T) {
	d, _, _ := worklogEnv("")
	d.enabled = false
	if err := worklogRun(d, nil); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("err %v", err)
	}
}
