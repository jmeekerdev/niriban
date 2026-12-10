package nudge

import (
	"strings"
	"time"
)

// optional picks at most one prompt that no event demanded: one on screen keeps it until Fresh runs out,
// a new one waits Gap after the last prompt was answered or ran out, and an ignored one is not repeated.
func (c Config) optional(in Input, plan func() []PlanTask) (Prompt, bool) {
	mid := midnight(in.Now)
	if in.Now.Before(mid.Add(c.DayStart)) || !in.Now.Before(mid.Add(c.DayEnd)) || in.choseToday(mid, "", "today") {
		return Prompt{}, false
	}
	var fresh []Prompt
	for _, p := range c.candidates(in, plan) {
		shown, ok := in.Shown[p.ID]
		if a, snoozed := in.Answered[p.ID]; snoozed && a.At.After(shown) {
			ok = false
		}
		switch {
		case !ok:
			fresh = append(fresh, p)
		case in.Now.Before(shown.Add(c.Fresh)):
			p.Shown = shown
			return p, true
		}
	}
	if len(fresh) == 0 || in.Now.Before(c.lastEnded(in, mid).Add(c.Gap)) {
		return Prompt{}, false
	}
	p := fresh[0]
	p.Shown = in.Now
	return p, true
}

// lastEnded is when today's latest prompt was answered or went unanswered for Fresh.
func (c Config) lastEnded(in Input, mid time.Time) time.Time {
	var last time.Time
	for _, a := range in.Answered {
		if a.At.After(last) && !a.At.Before(mid) {
			last = a.At
		}
	}
	for id, s := range in.Shown {
		if a, ok := in.Answered[id]; ok && !a.At.Before(s) {
			continue // ended when answered
		}
		if end := s.Add(c.Fresh); end.After(last) && !end.After(in.Now) {
			last = end
		}
	}
	return last
}

// choseToday reports whether a prompt whose id starts with prefix was answered with choice today.
func (in Input) choseToday(mid time.Time, prefix, choice string) bool {
	for id, a := range in.Answered {
		if a.Choice == choice && !a.At.Before(mid) && strings.HasPrefix(id, prefix) {
			return true
		}
	}
	return false
}

// candidates lists the optional prompts worth asking now, most pressing first.
func (c Config) candidates(in Input, plan func() []PlanTask) []Prompt {
	var out []Prompt
	add := func(p Prompt, ok bool) {
		if ok && !in.done(p.ID) {
			out = append(out, p)
		}
	}
	add(c.long(in))
	add(c.untasked(in, plan))
	add(c.drift(in, plan))
	for _, p := range c.deferred(in, plan) {
		add(p, true)
	}
	for _, p := range c.stalled(in, plan) {
		add(p, true)
	}
	return out
}
