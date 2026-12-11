// Package nudge decides when to ask the user something and turns their answers into events.
// Prompts are derived from the event log, so they survive restarts and vanish once answered.
package nudge

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

// Config bounds when prompts may appear; clock times are offsets from local midnight.
type Config struct {
	AwayMin, AwayMax     time.Duration // an absence this long is worth asking about
	LockMin              time.Duration // an absence with a lock in it is asked about from this long, however long; zero treats it like any other
	Fresh                time.Duration // ask about an absence this soon after it; show an optional prompt this long
	DayStart, DayEnd     time.Duration
	Gap                  time.Duration // quiet between optional prompts
	QuietStart, QuietEnd time.Duration // no prompts at all in between; equal means no quiet hours
	Midday               time.Duration // the drift check, or 3h before DayEnd if that is earlier
	Long, Untasked       time.Duration // check-in thresholds; zero turns one off
	StalledDays          int           // a worked task untouched this many days is stalled; zero turns it off
}

// Prompt is one question waiting for an answer.
type Prompt struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"` // away, eod, long, untasked, drift, defer or stalled
	From    time.Time `json:"from,omitzero"`
	To      time.Time `json:"to,omitzero"`
	Sec     int64     `json:"sec,omitempty"`     // away: its length; long, untasked: the stretch so far; drift: work time left
	Resume  *Resume   `json:"resume,omitempty"`  // what the user was on before stepping away
	Open    int       `json:"open,omitempty"`    // eod: unfinished planned tasks
	Task    *TaskRef  `json:"task,omitempty"`    // long, defer, stalled
	Count   int       `json:"count,omitempty"`   // defer: days deferred; stalled: days untouched; drift: tasks planned
	Touched int       `json:"touched,omitempty"` // drift: planned tasks worked on today
	Choices []Choice  `json:"choices"`
	Shown   time.Time `json:"shown,omitzero"` // when an optional prompt first appeared
}

// Choice is one answer button; Open names a web view (board, day, review) to open as well, Tip explains it.
type Choice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Open  string `json:"open,omitempty"`
	Tip   string `json:"tip,omitempty"`
}

// TaskRef names a task; ID is set for tasks on the board.
type TaskRef struct {
	ID    int64  `json:"id,omitempty"`
	Key   string `json:"key,omitempty"`
	Title string `json:"title"`
}

// Resume names the work interrupted by an absence and its time today.
type Resume struct {
	Label string `json:"label"`
	Task  string `json:"task,omitempty"`
	Sec   int64  `json:"sec"`
}

// Current is what is being credited now.
type Current struct {
	Label, Task     string
	Meeting, Manual bool
}

// PlanTask is a task on today's plan.
type PlanTask struct {
	ID         int64
	Key, Title string
	Deferrals  int // earlier days it was planned
	Started    bool
	Done       bool
}

// Stale is an open ticket last worked on before today.
type Stale struct {
	ID         int64
	Key, Title string
	Last       time.Time
}

// Input is today's picture; Plan and Stalled are called only when their answer matters.
type Input struct {
	Now      time.Time
	Current  *Current // nil while away
	Away     []attrib.Span
	Locked   []attrib.Span
	Segments []attrib.Segment
	Answered map[string]Answered  // today's answers
	Before   map[string]bool      // ids answered on earlier days
	Shown    map[string]time.Time // when optional prompts first appeared today
	Plan     func() []PlanTask
	Stalled  func() []Stale
}

// Answered is the user's answer to one prompt.
type Answered struct {
	At     time.Time
	Choice string
}

// done reports whether id needs no asking: answered for good, today or before.
func (in Input) done(id string) bool {
	a, ok := in.Answered[id]
	return ok && a.Choice != "later" || in.Before[id]
}

// Prompts lists what to ask now: never while away, in a meeting or in quiet hours.
func (c Config) Prompts(in Input) []Prompt {
	if in.Current == nil || in.Current.Meeting || c.quiet(in.Now) {
		return nil
	}
	plan := sync.OnceValue(func() []PlanTask {
		if in.Plan == nil {
			return nil
		}
		return in.Plan()
	})
	var out []Prompt
	if p, ok := c.away(in); ok {
		out = append(out, p)
	}
	if p, ok := c.endOfDay(in, plan); ok {
		out = append(out, p)
	}
	if len(out) == 0 {
		if p, ok := c.optional(in, plan); ok {
			out = append(out, p)
		}
	}
	return out
}

func (c Config) quiet(t time.Time) bool {
	off := t.Sub(midnight(t))
	return c.QuietEnd > c.QuietStart && off >= c.QuietStart && off < c.QuietEnd
}

// AwayID names an absence by its span, so an answer carries everything needed to log it.
func AwayID(from, to time.Time) string {
	return fmt.Sprintf("away:%d-%d", from.UnixMilli(), to.UnixMilli())
}

func (c Config) away(in Input) (Prompt, bool) {
	if len(in.Away) == 0 {
		return Prompt{}, false
	}
	a := in.Away[len(in.Away)-1]
	mid := midnight(a.Start)
	if in.Now.Sub(a.End) > c.Fresh || a.Start.Before(mid.Add(c.DayStart)) || !a.Start.Before(mid.Add(c.DayEnd)) {
		return Prompt{}, false
	}
	shortest, longest := c.AwayMin, c.AwayMax
	if c.LockMin > 0 && overlaps(a, in.Locked) {
		shortest, longest = c.LockMin, a.End.Sub(a.Start)
	}
	gap, ok := longestUncredited(a, in.Segments)
	if !ok || gap.End.Sub(gap.Start) < shortest || a.End.Sub(a.Start) > longest {
		return Prompt{}, false
	}
	id := AwayID(gap.Start, gap.End)
	if in.done(id) || in.answeredWithin(a) {
		return Prompt{}, false
	}
	return Prompt{ID: id, Kind: "away", From: gap.Start, To: gap.End, Sec: secs(gap.End.Sub(gap.Start)),
		Resume: resume(gap.Start, in.Segments, in.Current), Choices: choices["away"]}, true
}

// answeredWithin reports an answer to part of absence a, so logging some of it doesn't ask about the rest.
func (in Input) answeredWithin(a attrib.Span) bool {
	for id := range in.Answered {
		kind, span, _ := strings.Cut(id, ":")
		if from, to, err := awaySpan(span); kind == "away" && err == nil && !from.Before(a.Start) && !to.After(a.End) {
			return true
		}
	}
	return false
}

func overlaps(a attrib.Span, spans []attrib.Span) bool {
	for _, s := range spans {
		if s.Start.Before(a.End) && a.Start.Before(s.End) {
			return true
		}
	}
	return false
}

// longestUncredited is the longest part of a that no segment covers.
func longestUncredited(a attrib.Span, segs []attrib.Segment) (attrib.Span, bool) {
	var best attrib.Span
	cur := a.Start
	consider := func(end time.Time) {
		if end.Sub(cur) > best.End.Sub(best.Start) {
			best = attrib.Span{Start: cur, End: end}
		}
	}
	for _, s := range segs { // oldest first
		if !s.End.After(cur) || !s.Start.Before(a.End) {
			continue
		}
		if s.Start.After(cur) {
			consider(s.Start)
		}
		cur = s.End
	}
	if a.End.After(cur) {
		consider(a.End)
	}
	return best, best.End.After(best.Start)
}

// resume is the last work before t, unless the user is already back on it.
func resume(t time.Time, segs []attrib.Segment, cur *Current) *Resume {
	var last *attrib.Segment
	for i := range segs {
		if !segs[i].End.After(t) && !segs[i].Meeting {
			last = &segs[i]
		}
	}
	if last == nil || last.Label == cur.Label && last.Task == cur.Task {
		return nil
	}
	r := &Resume{Label: last.Label, Task: last.Task}
	for _, s := range segs {
		if s.Label == last.Label && s.Task == last.Task {
			r.Sec += secs(s.Duration())
		}
	}
	return r
}

func (c Config) endOfDay(in Input, plan func() []PlanTask) (Prompt, bool) {
	mid := midnight(in.Now)
	id := "eod:" + mid.Format(time.DateOnly)
	if in.Now.Before(mid.Add(c.DayEnd)) || in.done(id) {
		return Prompt{}, false
	}
	n := 0
	for _, t := range plan() {
		if !t.Done {
			n++
		}
	}
	return Prompt{ID: id, Kind: "eod", Open: n, Choices: choices["eod"]}, n > 0
}

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func secs(d time.Duration) int64 { return int64(d / time.Second) }
