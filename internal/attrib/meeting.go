package attrib

import (
	"maps"
	"slices"
	"strings"
	"time"
)

// meeting is a span during which one call tab was in a meeting.
type meeting struct {
	span
	name     string
	captured bool          // seen capturing mic/camera, not only playing audio
	sound    time.Duration // time actually audible, for audio-only meetings
}

func (m meeting) context() Context {
	c := Context{Label: "Meeting", Meeting: true, Task: anyJira.find(m.name), Confidence: Low}
	if m.name != "" {
		c.Label = "Meeting: " + m.name
	}
	if m.captured {
		c.Confidence = High
	}
	return c
}

// meetings tracks, per tab, when it holds the mic/camera or plays audio on a meeting site.
type meetings struct {
	opt              *Options
	capture, audible map[int64]*meeting // open spans by tab
	done             []meeting
}

func newMeetings(opt *Options) *meetings {
	return &meetings{opt: opt, capture: map[int64]*meeting{}, audible: map[int64]*meeting{}}
}

// observe opens and closes per-tab spans after a browser event changed the world.
func (ms *meetings) observe(t time.Time, w *world) {
	call := int64(-1)
	if w.browserRecording() {
		call = w.callTab(t)
	}
	for _, id := range ms.relevant(w, call) {
		tb := w.tabs[id]
		live := !joining(tb.title)
		capturing := tb.capturing || id == call
		name := callName(tb.url, tb.title)
		if name == slackHuddle {
			if h := w.huddle(); h != "" {
				name += ": " + h
			}
		}
		ms.track(ms.capture, id, t, live && capturing, name, true)
		ms.track(ms.audible, id, t, live && tb.audible && tb.meetingSite, name, false)
	}
}

// relevant lists, in id order, the tabs that can open or close a span: any other tab is quiet and has none open.
// Closed tabs stay in the world all day, so looking at every tab on every event grows quadratic.
func (ms *meetings) relevant(w *world, call int64) []int64 {
	var ids []int64
	for id, tb := range w.tabs {
		if tb.audible || tb.capturing || id == call || ms.capture[id] != nil || ms.audible[id] != nil {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

func (ms *meetings) track(open map[int64]*meeting, id int64, t time.Time, on bool, name string, captured bool) {
	m := open[id]
	switch {
	case on && m == nil:
		open[id] = &meeting{span: span{start: t}, name: name, captured: captured}
	case on && !strings.HasPrefix(m.name, name+": "): // a closing popup must not erase "Slack huddle: X"
		m.name = cmpOr(name, m.name)
	case on:
	case m != nil:
		m.end = t
		m.sound = m.len()
		ms.done = append(ms.done, *m)
		delete(open, id)
	}
}

// finish closes open spans at end, re-joins short splits, drops brief sounds and returns
// meetings sorted by start; captured spans come first so they win any overlap.
func (ms *meetings) finish(end time.Time, opt *Options) []meeting {
	for _, open := range []map[int64]*meeting{ms.capture, ms.audible} {
		for _, id := range slices.Sorted(maps.Keys(open)) {
			m := open[id]
			m.end = end
			m.sound = m.len()
			ms.done = append(ms.done, *m)
			delete(open, id)
		}
	}
	var captured, heard []meeting
	for _, m := range ms.done {
		if m.captured {
			captured = append(captured, m)
		} else {
			heard = append(heard, m)
		}
	}
	captured = joinMeetings(captured, captureJoin)
	heard = slices.DeleteFunc(joinMeetings(heard, audibleHold), func(m meeting) bool {
		return m.len() < audibleMin || m.sound < audibleSound
	})
	holdTail(captured, end, captureJoin)
	holdTail(heard, end, audibleHold)
	return append(captured, heard...)
}

// holdTail runs a meeting that went quiet within tol of end on to end: the pause may still be bridged.
func holdTail(ms []meeting, end time.Time, tol time.Duration) {
	for i := range ms {
		if !ms[i].end.Before(end.Add(-tol)) {
			ms[i].end = end
		}
	}
}

// joinMeetings merges spans (from any tab) that overlap or sit within tol, keeping the latest name.
func joinMeetings(ms []meeting, tol time.Duration) []meeting {
	slices.SortStableFunc(ms, func(a, b meeting) int { return a.start.Compare(b.start) })
	var out []meeting
	for _, m := range ms {
		if n := len(out); n > 0 && !m.start.After(out[n-1].end.Add(tol)) {
			p := &out[n-1]
			if m.end.After(p.end) {
				p.end = m.end
			}
			p.name = cmpOr(m.name, p.name)
			p.sound += m.sound
			continue
		}
		out = append(out, m)
	}
	return out
}
