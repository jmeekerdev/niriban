// Package worklog turns a day's ticket time into Jira worklogs and keeps one worklog per ticket per day.
package worklog

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

// Entry is one ticket's time on one day.
type Entry struct {
	Key      string
	Started  time.Time     // the first moment credited to it
	Measured time.Duration // what was credited
	D        time.Duration // Measured rounded to the step
	Comment  string
}

// Day is a day's draft: ticket entries, longest first, and the time no ticket got.
type Day struct {
	Entries    []Entry
	Unticketed time.Duration
	Step       time.Duration // what entries were rounded to
}

var issueKey = regexp.MustCompile(`^[A-Z][A-Z0-9_]+-[1-9][0-9]*$`)

// IsKey reports whether s looks like a Jira issue key.
func IsKey(s string) bool { return issueKey.MatchString(s) }

const commentLabels = 3

// Draft groups segments by Jira ticket and rounds each total to the nearest step.
func Draft(segs []attrib.Segment, step time.Duration) Day {
	day := Day{Step: step}
	labels := map[string]map[string]time.Duration{}
	for _, g := range segs {
		if !IsKey(g.Task) {
			day.Unticketed += g.Duration()
			continue
		}
		i := slices.IndexFunc(day.Entries, func(e Entry) bool { return e.Key == g.Task })
		if i < 0 {
			day.Entries = append(day.Entries, Entry{Key: g.Task, Started: g.Start})
			labels[g.Task] = map[string]time.Duration{}
			i = len(day.Entries) - 1
		}
		day.Entries[i].Measured += g.Duration()
		if !strings.Contains(g.Label, g.Task) { // the ticket's own page says nothing new
			labels[g.Task][g.Label] += g.Duration()
		}
	}
	for i := range day.Entries {
		e := &day.Entries[i]
		e.D = Round(e.Measured, step)
		e.Comment = strings.Join(top(labels[e.Key], commentLabels), "; ")
	}
	slices.SortStableFunc(day.Entries, func(a, b Entry) int { return cmp.Compare(b.Measured, a.Measured) })
	return day
}

// Round rounds d to the nearest step; halves round up.
func Round(d, step time.Duration) time.Duration {
	return (d + step/2) / step * step
}

// top names the n longest labels, longest first; ties go alphabetically.
func top(m map[string]time.Duration, n int) []string {
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	slices.SortFunc(names, func(a, b string) int { return cmp.Or(cmp.Compare(m[b], m[a]), strings.Compare(a, b)) })
	return names[:min(n, len(names))]
}
