package attrib

import (
	"cmp"
	"slices"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

// Sighting is the focus time one window or tab got, with the context it was given.
type Sighting struct {
	Subject
	Label, Task string
	Ignore      bool
	Dur         time.Duration
}

// Sightings totals focus time per window or tab in [from, to), longest first; meetings and manual time are not windows.
func Sightings(evs []event.Event, from, to time.Time, opt *Options) []Sighting {
	type agg struct {
		Sighting
		longest time.Duration
	}
	by := map[Subject]*agg{}
	for _, p := range replay(evs, from, to, opt) {
		if p.Seen == (Subject{}) || p.Meeting || p.Manual {
			continue
		}
		a := by[p.Seen]
		if a == nil {
			a = &agg{Sighting: Sighting{Subject: p.Seen}}
			by[p.Seen] = a
		}
		a.Dur += p.Duration()
		if p.Duration() > a.longest { // a window can change context (e.g. ssh); show its main one
			a.longest, a.Label, a.Task, a.Ignore = p.Duration(), p.Label, p.Task, p.Ignore
		}
	}
	out := make([]Sighting, 0, len(by))
	for _, a := range by {
		out = append(out, a.Sighting)
	}
	slices.SortFunc(out, func(a, b Sighting) int {
		return cmp.Or(cmp.Compare(b.Dur, a.Dur), cmp.Compare(a.AppID, b.AppID), cmp.Compare(a.URL, b.URL), cmp.Compare(a.Title, b.Title))
	})
	return out
}
