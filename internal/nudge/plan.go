package nudge

import (
	"fmt"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

// minDeferrals is how often a task is put off before asking what to do with it.
const minDeferrals = 3

// driftLead is how much of the day the drift check leaves, at the latest.
const driftLead = 3 * time.Hour

// drift asks, once a day from Midday (zero turns it off), whether the plan still fits when planned tasks have gone untouched.
func (c Config) drift(in Input, plan func() []PlanTask) (Prompt, bool) {
	mid := midnight(in.Now)
	if c.Midday <= 0 || in.Now.Before(mid.Add(min(c.Midday, c.DayEnd-driftLead))) {
		return Prompt{}, false
	}
	planned, touched := 0, 0
	for _, t := range plan() {
		planned++
		if t.Done || t.Started || worked(t.Key, t.Title, in.Segments) {
			touched++
		}
	}
	if planned < 2 || touched == planned {
		return Prompt{}, false
	}
	return Prompt{ID: "drift:" + mid.Format(time.DateOnly), Kind: "drift", Count: planned, Touched: touched,
		Sec: secs(mid.Add(c.DayEnd).Sub(in.Now)), Choices: choices["drift"]}, true
}

// deferred asks about open tasks put off at least minDeferrals days and not touched today;
// an answer holds until the task is put off three more times.
func (c Config) deferred(in Input, plan func() []PlanTask) []Prompt {
	var out []Prompt
	for _, t := range plan() {
		n := t.Deferrals
		if t.Done || t.Started || n < minDeferrals || worked(t.Key, t.Title, in.Segments) ||
			in.done(deferID(t.ID, n-1)) || in.done(deferID(t.ID, n-2)) {
			continue
		}
		out = append(out, Prompt{ID: deferID(t.ID, n), Kind: "defer", Count: n,
			Task: &TaskRef{ID: t.ID, Key: t.Key, Title: t.Title}, Choices: choices["defer"]})
	}
	return out
}

func deferID(task int64, n int) string { return fmt.Sprintf("defer:%d:%d", task, n) }

// stalled asks about tickets worked on before but untouched for StalledDays, unless today's plan has them.
func (c Config) stalled(in Input, plan func() []PlanTask) []Prompt {
	if c.StalledDays <= 0 || in.Stalled == nil {
		return nil
	}
	planned := map[int64]bool{}
	for _, t := range plan() {
		planned[t.ID] = true
	}
	today := midnight(in.Now)
	var out []Prompt
	for _, s := range in.Stalled() {
		days := int(today.Sub(midnight(s.Last)).Hours()/24 + 0.5)
		if planned[s.ID] || days < c.StalledDays || worked(s.Key, s.Title, in.Segments) {
			continue
		}
		out = append(out, Prompt{ID: fmt.Sprintf("stalled:%d:%s", s.ID, s.Last.Format(time.DateOnly)), Kind: "stalled",
			Count: days, Task: &TaskRef{ID: s.ID, Key: s.Key, Title: s.Title}, Choices: choices["stalled"]})
	}
	return out
}

// worked reports whether today's segments credit a task: a ticket by key, an ad-hoc task by its label.
func worked(key, title string, segs []attrib.Segment) bool {
	for _, s := range segs {
		if key != "" && s.Task == key || key == "" && s.Task == "" && s.Label == title {
			return true
		}
	}
	return false
}
