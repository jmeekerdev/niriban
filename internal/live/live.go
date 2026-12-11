// Package live keeps today's attribution current in the daemon and streams it to front-ends.
package live

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/nudge"
	"github.com/jmeekerdev/niriban/internal/remind"
	"github.com/jmeekerdev/niriban/internal/report"
)

// Lookback is how far before the day events are replayed, so focus and shell state carry over.
const Lookback = 12 * time.Hour

// State is one message on the state stream.
type State struct {
	At      time.Time      `json:"at"`
	Day     string         `json:"day"`
	Current *Current       `json:"current"` // nil while away, idle or locked
	Today   Today          `json:"today"`
	Prompts []nudge.Prompt `json:"prompts,omitempty"` // questions for the user, see package nudge
	// The daily goal and reminder rules, today's timed reminders still to come, and reminders just fired.
	Reminders *remind.Settings `json:"reminders,omitempty"`
	Upcoming  []remind.Timed   `json:"upcoming,omitempty"`
	Alerts    []remind.Alert   `json:"alerts,omitempty"`
	Shell     bool             `json:"shell,omitempty"` // niriban-shell is attached and shows prompts and reminders itself
}

// Current is the context being credited right now.
type Current struct {
	Label      string    `json:"label"`
	Task       string    `json:"task,omitempty"`
	User       string    `json:"user,omitempty"`
	Meeting    bool      `json:"meeting,omitempty"`
	Manual     bool      `json:"manual,omitempty"` // a timer the user started; they stop it
	Confidence string    `json:"confidence"`
	Since      time.Time `json:"since"`
	Sec        int64     `json:"sec"`
}

// Today is the day's totals so far, as in `niriban today`.
type Today struct {
	TrackedSec int64   `json:"tracked_sec"`
	MeetingSec int64   `json:"meeting_sec"`
	PeopleSec  int64   `json:"people_sec"`
	Contexts   []Total `json:"contexts"`
	Tasks      []Total `json:"tasks"`
	Users      []Total `json:"users,omitempty"`
}

// Total is time credited to one name.
type Total struct {
	Name string `json:"name"`
	Sec  int64  `json:"sec"`
}

// Tracker holds the events needed to attribute today and recomputes state on demand.
type Tracker struct {
	opt       *attrib.Options
	minReport time.Duration
	changed   chan struct{}
	nudges    *nudge.Config
	src       Sources
	shownMu   sync.Mutex
	shown     map[string]time.Time // optional prompts by when they first appeared, see nudge.Input.Shown
	remind    *remind.Engine

	mu  sync.Mutex
	evs []event.Event
}

func NewTracker(opt *attrib.Options, minReport time.Duration) *Tracker {
	return &Tracker{opt: opt, minReport: minReport, changed: make(chan struct{}, 1)}
}

// Sources give prompts what the event log does not hold; any may be nil.
type Sources struct {
	Plan    func(day string) []nudge.PlanTask // the day's plan, dropped tasks left out
	Stalled func(day string) []nudge.Stale    // open tickets last worked on before day
	Before  func(day string) map[string]bool  // prompt ids answered before day
}

// Nudge turns on prompts.
func (t *Tracker) Nudge(c nudge.Config, src Sources) {
	t.nudges, t.src, t.shown = &c, src, map[string]time.Time{}
}

// Remind turns on the daily goal and reminders.
func (t *Tracker) Remind(e *remind.Engine) { t.remind = e }

// Add records events in time order, at the store's millisecond precision.
func (t *Tracker) Add(evs ...event.Event) {
	t.mu.Lock()
	for _, e := range evs {
		e.TS = time.UnixMilli(e.TS.UnixMilli())
		i := len(t.evs)
		for i > 0 && t.evs[i-1].TS.After(e.TS) {
			i--
		}
		t.evs = slices.Insert(t.evs, i, e)
	}
	t.mu.Unlock()
	t.Refresh()
}

// Refresh asks Run to publish soon, e.g. after the rules change.
func (t *Tracker) Refresh() {
	select {
	case t.changed <- struct{}{}:
	default:
	}
}

// Len reports how many events are held.
func (t *Tracker) Len() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.evs)
}

// State attributes the local day containing now, dropping events too old to matter.
func (t *Tracker) State(now time.Time) State {
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	t.mu.Lock()
	keep := slices.IndexFunc(t.evs, func(e event.Event) bool { return !e.TS.Before(from.Add(-Lookback)) })
	if keep < 0 {
		keep = len(t.evs)
	}
	t.evs = slices.Delete(t.evs, 0, keep)
	segs := attrib.Build(t.evs, from, now, t.opt)
	var in nudge.Input
	if t.nudges != nil {
		in = nudge.Input{Now: now, Away: attrib.Away(t.evs, from, now), Locked: attrib.Locked(t.evs, from, now), Segments: segs, Answered: nudge.Answers(t.evs)}
	}
	t.mu.Unlock()

	s := State{At: now, Day: from.Format(time.DateOnly), Today: Totals(report.Summarize(segs, t.minReport))}
	if n := len(segs); n > 0 && !segs[n-1].End.Before(now) {
		s.Current = current(segs[n-1], now)
	}
	if t.nudges != nil {
		if c := s.Current; c != nil {
			in.Current = &nudge.Current{Label: c.Label, Task: c.Task, Meeting: c.Meeting, Manual: c.Manual}
		}
		s.Prompts = t.prompts(in, s.Day)
	}
	if t.remind != nil {
		t.reminders(&s, now)
	}
	return s
}

// prompts asks package nudge, remembering when each optional prompt first appeared today.
func (t *Tracker) prompts(in nudge.Input, day string) []nudge.Prompt {
	in.Plan = bind(t.src.Plan, day)
	in.Stalled = bind(t.src.Stalled, day)
	if t.src.Before != nil {
		in.Before = t.src.Before(day)
	}
	t.shownMu.Lock() // apart from mu: the sources may query the store
	defer t.shownMu.Unlock()
	mid := time.Date(in.Now.Year(), in.Now.Month(), in.Now.Day(), 0, 0, 0, 0, in.Now.Location())
	maps.DeleteFunc(t.shown, func(_ string, at time.Time) bool { return at.Before(mid) })
	in.Shown = maps.Clone(t.shown)
	ps := t.nudges.Prompts(in)
	for _, p := range ps {
		if !p.Shown.IsZero() {
			t.shown[p.ID] = p.Shown
		}
	}
	return ps
}

func (t *Tracker) reminders(s *State, now time.Time) {
	var a *remind.Activity
	if c := s.Current; c != nil {
		a = &remind.Activity{Label: c.Label, Tasked: c.Task != "" || c.Meeting}
	}
	set := t.remind.Settings()
	s.Reminders, s.Upcoming, s.Alerts = &set, remind.Upcoming(now, set.Timed), t.remind.Step(now, a)
}

func bind[T any](f func(string) T, day string) func() T {
	if f == nil {
		return nil
	}
	return func() T { return f(day) }
}

func current(g attrib.Segment, now time.Time) *Current {
	conf := "high"
	if g.Confidence == attrib.Low {
		conf = "low"
	}
	return &Current{Label: g.Label, Task: g.Task, User: g.User, Meeting: g.Meeting, Manual: g.Manual, Confidence: conf,
		Since: g.Start, Sec: secs(now.Sub(g.Start))}
}

// Totals is a summary in its stream form.
func Totals(s report.Summary) Today {
	return Today{TrackedSec: secs(s.Tracked), MeetingSec: secs(s.Meetings), PeopleSec: secs(s.People),
		Contexts: totals(s.Contexts), Tasks: totals(s.Tasks), Users: totals(s.Users)}
}

func totals(ts []report.Total) []Total {
	out := make([]Total, 0, len(ts))
	for _, t := range ts {
		out = append(out, Total{t.Name, secs(t.D)})
	}
	return out
}

func secs(d time.Duration) int64 { return int64(d / time.Second) }

// settle lets a burst of events (a focus change and its title updates) land before recomputing.
const settle = time.Second

// Run publishes the tracker's state shortly after new events and every tick until ctx ends.
func Run(ctx context.Context, t *Tracker, h *Hub, tick time.Duration) {
	publish := func() { h.Publish(t.State(time.Now())) }
	publish()
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	var pending <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.changed:
			if pending == nil {
				pending = time.After(settle)
			}
		case <-pending:
			pending = nil
			publish()
		case <-ticker.C:
			publish()
		}
	}
}
