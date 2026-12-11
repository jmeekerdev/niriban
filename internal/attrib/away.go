package attrib

import (
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

// Span is a stretch of time.
type Span struct{ Start, End time.Time }

// Away returns when the user was idle, locked or asleep within [from, to), merged and oldest first.
func Away(evs []event.Event, from, to time.Time) []Span {
	return awaySpans(evs, from, to, [3]bool{true, true, true})
}

// Locked returns when the screen was locked within [from, to), oldest first.
func Locked(evs []event.Event, from, to time.Time) []Span {
	return awaySpans(evs, from, to, [3]bool{false, true, false})
}

// awaySpans merges the idle, lock and sleep spans that want selects.
func awaySpans(evs []event.Event, from, to time.Time, want [3]bool) []Span {
	var (
		spans []span
		open  [3]time.Time // idle, lock, sleep
	)
	begin := func(i int, t time.Time) {
		if open[i].IsZero() {
			open[i] = t
		}
	}
	end := func(i int, t time.Time) {
		if open[i].IsZero() {
			return
		}
		if want[i] {
			spans = append(spans, span{open[i], t})
		}
		open[i] = time.Time{}
	}
	for _, e := range evs {
		switch e.Source + "." + e.Kind {
		case "idle.start":
			begin(0, e.TS.Add(-time.Duration(num(e.Data, "since_sec"))*time.Second))
		case "idle.end":
			end(0, e.TS)
		case "idle.lock":
			begin(1, e.TS)
		case "idle.unlock":
			end(1, e.TS)
		case "idle.sleep":
			begin(2, e.TS)
		case "idle.wake":
			end(2, e.TS)
		case "daemon.start":
			for i := range open {
				end(i, e.TS)
			}
		}
	}
	for i := range open {
		end(i, to)
	}
	var out []Span
	for _, s := range union(spans, 0) {
		s.start, s.end = later(s.start, from), earlier(s.end, to)
		if s.end.After(s.start) {
			out = append(out, Span{s.start, s.end})
		}
	}
	return out
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func earlier(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
