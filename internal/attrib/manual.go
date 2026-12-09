package attrib

import (
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

// override is time the user credited by hand; it outranks everything observed.
type override struct {
	span
	ctx Context
}

// manual collects the user's own timer (start/stop) and past entries, in the order they were logged.
type manual struct {
	list    []override
	running int // index of the open timer in list, or -1
}

func newManual() *manual { return &manual{running: -1} }

func (m *manual) apply(e event.Event) {
	switch e.Kind {
	case "start":
		m.stop(e.TS)
		if c, ok := manualContext(e.Data); ok {
			m.list = append(m.list, override{span{start: e.TS}, c})
			m.running = len(m.list) - 1
		}
	case "stop":
		m.stop(e.TS)
	case "entry":
		s := span{time.UnixMilli(num(e.Data, "from_ms")), time.UnixMilli(num(e.Data, "to_ms"))}
		if c, ok := manualContext(e.Data); ok && s.end.After(s.start) {
			m.list = append(m.list, override{s, c})
		}
	}
}

func (m *manual) stop(t time.Time) {
	if m.running >= 0 {
		m.list[m.running].end = t
		m.running = -1
	}
}

// finish closes a still-running timer at end and returns every override.
func (m *manual) finish(end time.Time) []override {
	m.stop(end)
	return m.list
}

// overrideAt returns the most recently logged override covering t.
func overrideAt(list []override, t time.Time) (Context, bool) {
	for i := len(list) - 1; i >= 0; i-- {
		if o := list[i]; !t.Before(o.start) && t.Before(o.end) {
			return o.ctx, true
		}
	}
	return Context{}, false
}

func manualContext(d map[string]any) (Context, bool) {
	if flag(d, "ignore") {
		return Context{Ignore: true, Manual: true}, true
	}
	c := Context{Label: cmpOr(str(d, "label"), str(d, "task")), Task: str(d, "task"), Meeting: flag(d, "meeting"),
		Manual: true, Confidence: High}
	if c.Meeting && !strings.HasPrefix(c.Label, "Meeting: ") {
		c.Label = "Meeting: " + c.Label
	}
	return c, c.Label != "" && c.Label != "Meeting: "
}
