package nudge

import (
	"testing"

	"github.com/jmeekerdev/niriban/internal/event"
)

func TestAnswerAwayLogsTheTime(t *testing.T) {
	id := AwayID(at(10, 0), at(10, 25))
	ws, err := Answer(id, "people", "Sam: db access")
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 2 || ws[0].Source != "manual" || ws[0].Kind != "entry" {
		t.Fatalf("wires %+v", ws)
	}
	d := ws[0].Data
	if d["from_ms"] != at(10, 0).UnixMilli() || d["to_ms"] != at(10, 25).UnixMilli() || d["label"] != "Drop-in / 1:1: Sam: db access" {
		t.Fatalf("entry %+v", d)
	}
	assertDismiss(t, ws[1], id, "people")

	ws, _ = Answer(id, "meeting", "")
	if ws[0].Data["meeting"] != true || ws[0].Data["label"] != "Meeting" {
		t.Fatalf("meeting entry %+v", ws[0].Data)
	}
}

func TestAnswerBreakOrIgnoreOnlyDismisses(t *testing.T) {
	id := AwayID(at(10, 0), at(10, 25))
	for _, c := range []string{"break", "ignore"} {
		ws, err := Answer(id, c, "")
		if err != nil || len(ws) != 1 {
			t.Fatalf("%s: %+v %v", c, ws, err)
		}
		assertDismiss(t, ws[0], id, c)
	}
}

func TestAnswerEndOfDay(t *testing.T) {
	ws, err := Answer("eod:2026-12-10", "done", "")
	if err != nil || len(ws) != 1 {
		t.Fatalf("%+v %v", ws, err)
	}
	assertDismiss(t, ws[0], "eod:2026-12-10", "done")
}

func TestAnswerRejectsNonsense(t *testing.T) {
	for _, a := range [][2]string{{"away:1-2", "dance"}, {"away:x", "break"}, {"away:5-2", "break"}, {"lunch:1", "done"}, {"eod:2026-12-10", "people"}} {
		if _, err := Answer(a[0], a[1], ""); err == nil {
			t.Errorf("%v: no error", a)
		}
	}
}

func TestAnswerEventsPassTheSchema(t *testing.T) {
	ws, _ := Answer(AwayID(at(10, 0), at(10, 25)), "people", "note")
	for _, w := range ws {
		e := event.Event{Source: w.Source, Kind: w.Kind, Data: w.Data}
		if err := event.Validate(&e); err != nil {
			t.Fatalf("%s.%s: %v", w.Source, w.Kind, err)
		}
	}
}

func TestDismissed(t *testing.T) {
	evs := []event.Event{
		{Source: "nudge", Kind: "dismiss", Data: map[string]any{"id": "eod:2026-12-10", "choice": "done"}},
		{Source: "manual", Kind: "stop", Data: map[string]any{}},
	}
	if d := Dismissed(evs); !d["eod:2026-12-10"] || len(d) != 1 {
		t.Fatalf("dismissed %v", d)
	}
}

func assertDismiss(t *testing.T, w event.Wire, id, choice string) {
	t.Helper()
	if w.Source != "nudge" || w.Kind != "dismiss" || w.Data["id"] != id || w.Data["choice"] != choice {
		t.Fatalf("dismiss %+v", w)
	}
}
