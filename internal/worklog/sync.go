package worklog

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/jira"
)

// Remote is the Jira API worklogs need.
type Remote interface {
	Me() (string, error)
	Search(q string) ([]jira.Issue, error)
	Worklogs(key string, from, to time.Time) ([]jira.Worklog, error)
	AddWorklog(key string, w jira.Worklog) (string, error)
	UpdateWorklog(key string, w jira.Worklog) error
	DeleteWorklog(key, id string) error
}

// Review is a day's draft next to what Jira already has, for approval.
type Review struct {
	Date          string `json:"date"`
	UnticketedSec int64  `json:"unticketed_sec"`
	StepSec       int64  `json:"step_sec"`
	Entries       []Item `json:"entries"`
}

// Item is one ticket's proposed worklog.
type Item struct {
	Key         string    `json:"key"`
	Summary     string    `json:"summary,omitempty"`
	Started     time.Time `json:"started"`
	MeasuredSec int64     `json:"measured_sec"`
	Seconds     int64     `json:"seconds"` // proposed: measured, rounded
	Comment     string    `json:"comment"`
	Logged      *Logged   `json:"logged,omitempty"`    // niriban's worklog for this day
	OtherSec    int64     `json:"other_sec,omitempty"` // your other worklogs that day, made in Jira itself
	Error       string    `json:"error,omitempty"`
}

// Logged is the worklog niriban posted earlier.
type Logged struct {
	ID      string `json:"id"`
	Seconds int64  `json:"seconds"`
	Comment string `json:"comment"`
}

// Want is an approved worklog; Seconds 0 removes niriban's worklog for the day.
type Want struct {
	Key     string    `json:"key"`
	Started time.Time `json:"started"`
	Seconds int64     `json:"seconds"`
	Comment string    `json:"comment"`
}

// Result says what posting one Want did: created, updated, deleted, unchanged or skipped.
type Result struct {
	Key    string `json:"key"`
	Action string `json:"action,omitempty"`
	ID     string `json:"id,omitempty"`
	Error  string `json:"error,omitempty"`
}

func dateOf(t time.Time) string { return t.Format(time.DateOnly) }

func secs(d time.Duration) int64 { return int64(d / time.Second) }

// NewReview looks up each entry's ticket and existing worklogs for the day [from, to).
func NewReview(r Remote, from, to time.Time, day Day) Review {
	rev := Review{Date: dateOf(from), UnticketedSec: secs(day.Unticketed), StepSec: secs(day.Step), Entries: []Item{}}
	me, meErr := r.Me()
	for _, e := range day.Entries {
		it := Item{Key: e.Key, Started: e.Started, MeasuredSec: secs(e.Measured), Seconds: secs(e.D), Comment: e.Comment}
		if meErr != nil {
			it.Error = meErr.Error()
		} else if err := it.lookUp(r, me, from, to); err != nil {
			it.Error = err.Error()
		}
		rev.Entries = append(rev.Entries, it)
	}
	return rev
}

var errNoTicket = errors.New("no such ticket")

func (it *Item) lookUp(r Remote, me string, from, to time.Time) error {
	issues, err := r.Search(it.Key)
	if err != nil {
		return err
	}
	if len(issues) == 0 {
		return errNoTicket
	}
	it.Summary = issues[0].Summary
	ours, others, err := mine(r, me, it.Key, from, to)
	if err != nil {
		return err
	}
	if ours != nil {
		it.Logged = &Logged{ID: ours.ID, Seconds: secs(ours.D), Comment: ours.Comment}
		it.Comment = ours.Comment
	}
	it.OtherSec = secs(others)
	return nil
}

// mine finds niriban's worklog for the day and totals your other worklogs that day.
func mine(r Remote, me, key string, from, to time.Time) (*jira.Worklog, time.Duration, error) {
	logs, err := r.Worklogs(key, from, to)
	if err != nil {
		return nil, 0, err
	}
	var (
		ours   *jira.Worklog
		others time.Duration
	)
	for i, w := range logs {
		switch {
		case w.Author != me:
		case w.Day == dateOf(from) && ours == nil:
			ours = &logs[i]
		default:
			others += w.D
		}
	}
	return ours, others, nil
}

// Post makes Jira match the approved worklogs for the day [from, to), one worklog per ticket.
func Post(r Remote, from, to time.Time, wants []Want) []Result {
	out := make([]Result, 0, len(wants))
	me, meErr := r.Me()
	for _, w := range wants {
		res := Result{Key: w.Key}
		var err error
		if err = meErr; err == nil {
			res.Action, res.ID, err = post(r, me, from, to, w)
		}
		if err != nil {
			res.Error = err.Error()
		}
		out = append(out, res)
	}
	return out
}

func post(r Remote, me string, from, to time.Time, w Want) (action, id string, err error) {
	switch {
	case !IsKey(w.Key):
		return "", "", fmt.Errorf("%q is not a ticket key", w.Key)
	case w.Started.Before(from) || !w.Started.Before(to):
		return "", "", fmt.Errorf("started %s is not on %s", w.Started.Format(time.RFC3339), dateOf(from))
	case w.Seconds != 0 && w.Seconds < 60:
		return "", "", errors.New("a worklog needs at least a minute")
	}
	ours, _, err := mine(r, me, w.Key, from, to)
	if err != nil {
		return "", "", err
	}
	log := jira.Worklog{Started: w.Started, D: time.Duration(w.Seconds) * time.Second, Comment: strings.TrimSpace(w.Comment), Day: dateOf(from)}
	switch {
	case ours == nil && w.Seconds == 0:
		return "skipped", "", nil
	case ours == nil:
		id, err := r.AddWorklog(w.Key, log)
		return "created", id, err
	case w.Seconds == 0:
		return "deleted", ours.ID, r.DeleteWorklog(w.Key, ours.ID)
	case ours.D == log.D && ours.Started.Equal(log.Started) && ours.Comment == log.Comment:
		return "unchanged", ours.ID, nil
	}
	log.ID = ours.ID
	return "updated", ours.ID, r.UpdateWorklog(w.Key, log)
}
