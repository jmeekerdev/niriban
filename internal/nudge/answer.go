package nudge

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/report"
)

// Every optional prompt can be put off for a while or for the rest of the day.
var putOff = []Choice{{ID: "later", Label: "Later"}, {ID: "today", Label: "Not today"}}

// choices lists each prompt kind's answers; untasked prompts also offer task:KEY for a few tickets.
var choices = map[string][]Choice{
	"away": {{ID: "people", Label: "Drop-in / 1:1"}, {ID: "meeting", Label: "Meeting"}, {ID: "break", Label: "Break"},
		{ID: "ignore", Label: "Ignore"}},
	"eod":      {{ID: "done", Label: "Review", Open: "review"}, {ID: "done", Label: "Not today"}},
	"long":     append([]Choice{{ID: "yes", Label: "Yes"}, {ID: "fix", Label: "No", Open: "day", Tip: "Opens the day view to edit the timeline if needed"}}, putOff...),
	"untasked": append([]Choice{{ID: "fix", Label: "Something else", Open: "day"}, {ID: "ignore", Label: "Not task work"}}, putOff...),
	"drift":    append([]Choice{{ID: "board", Label: "Replan", Open: "board"}, {ID: "fine", Label: "Fine"}}, putOff...),
	"defer":    append([]Choice{{ID: "first", Label: "Do it first"}, {ID: "drop", Label: "Drop"}, {ID: "keep", Label: "Keep"}}, putOff...),
	"stalled":  append([]Choice{{ID: "plan", Label: "Plan today"}, {ID: "drop", Label: "Drop"}, {ID: "keep", Label: "Keep"}}, putOff...),
}

var awayLabels = map[string]string{"people": report.PeopleLabel, "meeting": "Meeting"}

var ticket = regexp.MustCompile(`^[A-Z][A-Z0-9]+-\d+$`)

// Reply carries what the user added to a choice: a few words, and for an absence the minutes to log from its start.
type Reply struct {
	Note string
	Min  int // zero logs the whole absence
}

// Answer returns the events recording the user's choice at time at: always a dismissal, plus any time entry.
func Answer(id, choice string, r Reply, at time.Time) ([]event.Wire, error) {
	kind, rest, _ := strings.Cut(id, ":")
	key, isTask := strings.CutPrefix(choice, "task:")
	valid := slices.ContainsFunc(choices[kind], func(c Choice) bool { return c.ID == choice }) ||
		kind == "untasked" && (isTask && ticket.MatchString(key) || choice == "rule")
	if !valid {
		return nil, fmt.Errorf("nudge: %q is not an answer to %q (want one of %s)", choice, id, choiceIDs(kind))
	}
	dismiss := event.Wire{Source: "nudge", Kind: "dismiss", Data: map[string]any{"id": id, "choice": choice}}
	switch kind {
	case "away":
		return awayAnswer(rest, id, choice, r, dismiss)
	case "untasked":
		if !isTask {
			return []event.Wire{dismiss}, nil
		}
		from, err := strconv.ParseInt(rest, 10, 64)
		if err != nil || from >= at.UnixMilli() {
			return nil, fmt.Errorf("nudge: bad id %q: want untasked:FROM_MS before now", id)
		}
		return []event.Wire{entry(time.UnixMilli(from), at, key, key, false), dismiss}, nil
	}
	return []event.Wire{dismiss}, nil
}

func awayAnswer(span, id, choice string, r Reply, dismiss event.Wire) ([]event.Wire, error) {
	from, to, err := awaySpan(span)
	if err != nil {
		return nil, fmt.Errorf("nudge: bad id %q: %w", id, err)
	}
	if r.Min < 0 {
		return nil, fmt.Errorf("nudge: %d minutes is not a length of time", r.Min)
	}
	label, logs := awayLabels[choice]
	if !logs {
		return []event.Wire{dismiss}, nil
	}
	if note := strings.TrimSpace(r.Note); note != "" {
		label += ": " + note
	}
	if end := from.Add(time.Duration(r.Min) * time.Minute); r.Min > 0 && end.Before(to) {
		to = end
	}
	return []event.Wire{entry(from, to, label, "", choice == "meeting"), dismiss}, nil
}

func entry(from, to time.Time, label, task string, meeting bool) event.Wire {
	d := map[string]any{"from_ms": from.UnixMilli(), "to_ms": to.UnixMilli(), "label": label, "meeting": meeting}
	if task != "" {
		d["task"] = task
	}
	return event.Wire{Source: "manual", Kind: "entry", Data: d}
}

func choiceIDs(kind string) string {
	var ids []string
	for _, c := range choices[kind] {
		if !slices.Contains(ids, c.ID) {
			ids = append(ids, c.ID)
		}
	}
	if kind == "untasked" {
		ids = append(ids, "rule", "task:KEY")
	}
	return strings.Join(ids, "|")
}

func awaySpan(s string) (time.Time, time.Time, error) {
	a, b, ok := strings.Cut(s, "-")
	f, err1 := strconv.ParseInt(a, 10, 64)
	t, err2 := strconv.ParseInt(b, 10, 64)
	if !ok || err1 != nil || err2 != nil || t <= f {
		return time.Time{}, time.Time{}, errors.New("want away:FROM_MS-TO_MS")
	}
	return time.UnixMilli(f), time.UnixMilli(t), nil
}

// Answers collects today's answers by prompt id, the latest winning.
func Answers(evs []event.Event) map[string]Answered {
	out := map[string]Answered{}
	for _, e := range evs {
		if e.Source == "nudge" && e.Kind == "dismiss" {
			if id, ok := e.Data["id"].(string); ok {
				c, _ := e.Data["choice"].(string)
				out[id] = Answered{At: e.TS, Choice: c}
			}
		}
	}
	return out
}

// Effect is a change to the plan that an answer asks for.
type Effect struct {
	Task int64
	Do   string // drop, first (top of today's plan) or plan (add to today's plan)
}

// EffectOf reads the plan change, if any, from a dismissal event.
func EffectOf(e event.Event) (Effect, bool) {
	if e.Source != "nudge" || e.Kind != "dismiss" {
		return Effect{}, false
	}
	id, _ := e.Data["id"].(string)
	choice, _ := e.Data["choice"].(string)
	kind, rest, _ := strings.Cut(id, ":")
	task, _, _ := strings.Cut(rest, ":")
	n, err := strconv.ParseInt(task, 10, 64)
	acts := map[string][]string{"defer": {"drop", "first"}, "stalled": {"drop", "plan"}}[kind]
	if err != nil || !slices.Contains(acts, choice) {
		return Effect{}, false
	}
	return Effect{Task: n, Do: choice}, true
}
