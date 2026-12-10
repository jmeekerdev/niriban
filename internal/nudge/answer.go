package nudge

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/report"
)

// Choices lists each prompt kind's answers; away answers that name work log the absence as that.
var Choices = map[string][]string{"away": {"people", "meeting", "break", "ignore"}, "eod": {"done"}}

var awayLabels = map[string]string{"people": report.PeopleLabel, "meeting": "Meeting"}

// Answer returns the events recording the user's choice: always a dismissal, plus any time entry.
func Answer(id, choice, note string) ([]event.Wire, error) {
	kind, rest, _ := strings.Cut(id, ":")
	if !slices.Contains(Choices[kind], choice) {
		return nil, fmt.Errorf("nudge: %q is not an answer to %q (want one of %v)", choice, id, Choices[kind])
	}
	dismiss := event.Wire{Source: "nudge", Kind: "dismiss", Data: map[string]any{"id": id, "choice": choice}}
	label, logs := awayLabels[choice]
	if kind != "away" {
		return []event.Wire{dismiss}, nil
	}
	from, to, err := awaySpan(rest)
	if err != nil {
		return nil, fmt.Errorf("nudge: bad id %q: %w", id, err)
	}
	if !logs {
		return []event.Wire{dismiss}, nil
	}
	if note = strings.TrimSpace(note); note != "" {
		label += ": " + note
	}
	entry := event.Wire{Source: "manual", Kind: "entry", Data: map[string]any{
		"from_ms": from.UnixMilli(), "to_ms": to.UnixMilli(), "label": label, "meeting": choice == "meeting"}}
	return []event.Wire{entry, dismiss}, nil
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

// Dismissed collects the ids of prompts already answered.
func Dismissed(evs []event.Event) map[string]bool {
	out := map[string]bool{}
	for _, e := range evs {
		if e.Source == "nudge" && e.Kind == "dismiss" {
			if id, ok := e.Data["id"].(string); ok {
				out[id] = true
			}
		}
	}
	return out
}
