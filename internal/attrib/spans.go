package attrib

import (
	"slices"
	"sort"
	"time"
)

// span is a half-open interval [start, end).
type span struct{ start, end time.Time }

func (s span) len() time.Duration { return s.end.Sub(s.start) }

// spanSet is a sorted list of disjoint spans.
type spanSet []span

// union sorts spans and merges any that overlap or are within tol of each other.
func union(spans []span, tol time.Duration) spanSet {
	s := slices.Clone(spans)
	slices.SortFunc(s, func(a, b span) int { return a.start.Compare(b.start) })
	var out spanSet
	for _, x := range s {
		if !x.end.After(x.start) {
			continue
		}
		if n := len(out); n > 0 && !x.start.After(out[n-1].end.Add(tol)) {
			if x.end.After(out[n-1].end) {
				out[n-1].end = x.end
			}
			continue
		}
		out = append(out, x)
	}
	return out
}

func (ss spanSet) contains(t time.Time) bool {
	i := sort.Search(len(ss), func(i int) bool { return ss[i].end.After(t) })
	return i < len(ss) && !t.Before(ss[i].start)
}
