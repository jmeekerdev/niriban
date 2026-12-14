// Package report renders attributed segments for the CLI: daily totals and the timeline.
package report

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

// Total is time credited to one context or task.
type Total struct {
	Name string
	D    time.Duration
}

// Summary is one day's totals.
type Summary struct {
	Tracked, Meetings time.Duration
	People            time.Duration // unplanned drop-ins and 1:1s logged from away prompts
	First, Last       time.Time
	Contexts, Tasks   []Total
	Users             []Total // focused time per user; empty unless another user's windows appear
}

// You names the reporting user in the users section.
const You = "you"

// PeopleLabel heads manual entries for unplanned time with people; a note may follow after ": ".
const PeopleLabel = "Drop-in / 1:1"

// Unassigned names time with no task.
const Unassigned = "Unassigned"

// Summarize totals segments by context and task; contexts under minReport fold into "small stuff".
func Summarize(segs []attrib.Segment, minReport time.Duration) Summary {
	var s Summary
	if len(segs) == 0 {
		return s
	}
	s.First, s.Last = segs[0].Start, segs[len(segs)-1].End
	var contexts, tasks, users []Total
	others := false
	for _, g := range segs {
		s.Tracked += g.Duration()
		if g.Meeting {
			s.Meetings += g.Duration()
		}
		if !g.Meeting && (g.Label == PeopleLabel || strings.HasPrefix(g.Label, PeopleLabel+": ")) {
			s.People += g.Duration()
		}
		contexts = add(contexts, g.Label, g.Duration())
		tasks = add(tasks, cmp.Or(g.Task, Unassigned), g.Duration())
		users = add(users, cmp.Or(g.User, You), g.Duration())
		others = others || g.User != ""
	}
	if others {
		s.Users = byDuration(users)
	}
	small, n := time.Duration(0), 0
	for _, c := range byDuration(contexts) {
		if c.D < minReport {
			small, n = small+c.D, n+1
			continue
		}
		s.Contexts = append(s.Contexts, c)
	}
	if n > 0 {
		s.Contexts = append(s.Contexts, Total{fmt.Sprintf("small stuff (%d)", n), small})
	}
	// Unassigned goes last: it is what is left, not a task.
	s.Tasks = byDuration(tasks)
	if i := slices.IndexFunc(s.Tasks, func(t Total) bool { return t.Name == Unassigned }); i >= 0 {
		rest := s.Tasks[i]
		s.Tasks = append(slices.Delete(s.Tasks, i, i+1), rest)
	}
	return s
}

func add(ts []Total, name string, d time.Duration) []Total {
	if i := slices.IndexFunc(ts, func(t Total) bool { return t.Name == name }); i >= 0 {
		ts[i].D += d
		return ts
	}
	return append(ts, Total{name, d})
}

// byDuration sorts longest first; ties keep first-seen order.
func byDuration(ts []Total) []Total {
	out := slices.Clone(ts)
	slices.SortStableFunc(out, func(a, b Total) int { return cmp.Compare(b.D, a.D) })
	return out
}

// WriteToday prints the day's header line, context totals and task totals.
func WriteToday(w io.Writer, s Summary, day time.Time) {
	if s.Tracked == 0 {
		fmt.Fprintf(w, "%s   nothing recorded\n", day.Format("Mon 02 Jan 2006"))
		return
	}
	fmt.Fprintf(w, "%s   %s–%s   tracked %s   meetings %s\n", day.Format("Mon 02 Jan 2006"),
		s.First.Format("15:04"), s.Last.Format("15:04"), Dur(s.Tracked), Dur(s.Meetings))
	for _, sec := range []struct {
		title string
		rows  []Total
	}{{"Contexts", s.Contexts}, {"Tasks", s.Tasks}, {"By user", s.Users}} {
		if len(sec.rows) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n%s\n", sec.title)
		for _, t := range sec.rows {
			fmt.Fprintf(w, "  %5s  %s\n", Dur(t.D), t.Name)
		}
	}
}

// WriteTimeline prints segments in order; runs of segments shorter than brief fold into one line,
// and uncredited gaps (away, idle, off) of at least brief show as "(away)".
func WriteTimeline(w io.Writer, segs []attrib.Segment, brief time.Duration) {
	for i := 0; i < len(segs); i++ {
		g := segs[i]
		if i > 0 && g.Start.Sub(segs[i-1].End) >= max(brief, time.Minute) {
			line(w, segs[i-1].End, g.Start, g.Start.Sub(segs[i-1].End), "(away)")
		}
		if g.Duration() < brief {
			j := i
			for j+1 < len(segs) && segs[j+1].Duration() < brief && segs[j+1].Start.Equal(segs[j].End) {
				j++
			}
			if j > i {
				var (
					d      time.Duration
					totals []Total
				)
				for _, s := range segs[i : j+1] {
					d += s.Duration()
					totals = add(totals, s.Label, s.Duration())
				}
				line(w, g.Start, segs[j].End, d, fmt.Sprintf("· %d brief (%s)", j-i+1, topNames(totals, 3)))
				i = j
				continue
			}
		}
		name := g.Label
		if g.Task != "" {
			name += " [" + g.Task + "]"
		}
		if g.Confidence == attrib.Low {
			name += " ?"
		}
		line(w, g.Start, g.End, g.Duration(), name)
	}
}

// topNames lists the n longest totals, longest first.
func topNames(ts []Total, n int) string {
	ts = byDuration(ts)
	names := make([]string, 0, n)
	for _, t := range ts[:min(n, len(ts))] {
		names = append(names, t.Name)
	}
	return strings.Join(names, ", ")
}

func line(w io.Writer, from, to time.Time, d time.Duration, name string) {
	fmt.Fprintf(w, "%s–%s  %6s  %s\n", from.Format("15:04"), to.Format("15:04"), Dur(d), name)
}

// Dur formats a duration in minutes: "42m" or "1h05m".
func Dur(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	switch {
	case d > 0 && m == 0:
		return "<1m"
	case m >= 60:
		return fmt.Sprintf("%dh%02dm", m/60, m%60)
	}
	return fmt.Sprintf("%dm", m)
}

// TimelineSegment is one attributed segment in `timeline -json`, for front-ends.
type TimelineSegment struct {
	Start      time.Time       `json:"start"`
	End        time.Time       `json:"end"`
	Sec        int64           `json:"sec"`
	Label      string          `json:"label"`
	Task       string          `json:"task,omitempty"`
	User       string          `json:"user,omitempty"`
	Meeting    bool            `json:"meeting,omitempty"`
	Manual     bool            `json:"manual,omitempty"`
	Confidence string          `json:"confidence"`
	Seen       *attrib.Subject `json:"seen,omitempty"` // the window the label came from, for making rules
}

// Timeline converts segments to their front-end form.
func Timeline(segs []attrib.Segment) []TimelineSegment {
	out := make([]TimelineSegment, 0, len(segs))
	for _, g := range segs {
		conf := "high"
		if g.Confidence == attrib.Low {
			conf = "low"
		}
		ts := TimelineSegment{Start: g.Start, End: g.End, Sec: int64(g.Duration() / time.Second), Label: g.Label,
			Task: g.Task, User: g.User, Meeting: g.Meeting, Manual: g.Manual, Confidence: conf}
		if g.Seen != (attrib.Subject{}) {
			ts.Seen = &g.Seen
		}
		out = append(out, ts)
	}
	return out
}

// WriteTimelineJSON writes every segment unfolded; front-ends decide how to draw short ones.
func WriteTimelineJSON(w io.Writer, segs []attrib.Segment) error {
	return json.NewEncoder(w).Encode(Timeline(segs))
}
