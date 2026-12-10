// Package nudge decides when to ask the user something and turns their answers into events.
// Prompts are derived from the event log, so they survive restarts and vanish once answered.
package nudge

import (
	"fmt"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

// Config bounds when prompts may appear; DayStart and DayEnd are offsets from local midnight.
type Config struct {
	AwayMin, AwayMax time.Duration // an absence this long is worth asking about
	Fresh            time.Duration // ask only this soon after returning
	DayStart, DayEnd time.Duration
}

// Prompt is one question waiting for an answer.
type Prompt struct {
	ID     string    `json:"id"`
	Kind   string    `json:"kind"` // away or eod
	From   time.Time `json:"from,omitzero"`
	To     time.Time `json:"to,omitzero"`
	Sec    int64     `json:"sec,omitempty"`
	Resume *Resume   `json:"resume,omitempty"` // what the user was on before stepping away
	Open   int       `json:"open,omitempty"`   // eod: unfinished planned tasks
}

// Resume names the work interrupted by an absence and its time today.
type Resume struct {
	Label string `json:"label"`
	Task  string `json:"task,omitempty"`
	Sec   int64  `json:"sec"`
}

// Current is what is being credited now.
type Current struct {
	Label, Task string
	Meeting     bool
}

// Input is today's picture; OpenPlan is called only when its answer matters.
type Input struct {
	Now       time.Time
	Current   *Current // nil while away
	Away      []attrib.Span
	Segments  []attrib.Segment
	Dismissed map[string]bool
	OpenPlan  func() int
}

// Prompts lists what to ask now: never while away or in a meeting.
func (c Config) Prompts(in Input) []Prompt {
	if in.Current == nil || in.Current.Meeting {
		return nil
	}
	var out []Prompt
	if p, ok := c.away(in); ok {
		out = append(out, p)
	}
	if p, ok := c.endOfDay(in); ok {
		out = append(out, p)
	}
	return out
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
	gap, ok := longestUncredited(a, in.Segments)
	if !ok || gap.End.Sub(gap.Start) < c.AwayMin || a.End.Sub(a.Start) > c.AwayMax {
		return Prompt{}, false
	}
	id := AwayID(gap.Start, gap.End)
	if in.Dismissed[id] {
		return Prompt{}, false
	}
	return Prompt{ID: id, Kind: "away", From: gap.Start, To: gap.End, Sec: secs(gap.End.Sub(gap.Start)),
		Resume: resume(gap.Start, in.Segments, in.Current)}, true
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

func (c Config) endOfDay(in Input) (Prompt, bool) {
	mid := midnight(in.Now)
	id := "eod:" + mid.Format(time.DateOnly)
	if in.Now.Before(mid.Add(c.DayEnd)) || in.Dismissed[id] || in.OpenPlan == nil {
		return Prompt{}, false
	}
	n := in.OpenPlan()
	return Prompt{ID: id, Kind: "eod", Open: n}, n > 0
}

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func secs(d time.Duration) int64 { return int64(d / time.Second) }
