package nudge

import (
	"fmt"
	"testing"

	"github.com/jmeekerdev/niriban/internal/event"
)

func TestAnswerAwayLogsTheTime(t *testing.T) {
	id := AwayID(at(10, 0), at(10, 25))
	ws, err := Answer(id, "people", Reply{Note: "Sam: db access"}, at(10, 30))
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

	ws, _ = Answer(id, "meeting", Reply{}, at(10, 30))
	if ws[0].Data["meeting"] != true || ws[0].Data["label"] != "Meeting" {
		t.Fatalf("meeting entry %+v", ws[0].Data)
	}
}

func TestAnswerAwayWithPartOfTheTime(t *testing.T) {
	id := AwayID(at(10, 0), at(11, 30))
	ws, err := Answer(id, "meeting", Reply{Note: "Design review", Min: 60}, at(11, 35))
	if err != nil {
		t.Fatal(err)
	}
	d := ws[0].Data
	if d["from_ms"] != at(10, 0).UnixMilli() || d["to_ms"] != at(11, 0).UnixMilli() || d["label"] != "Meeting: Design review" {
		t.Fatalf("entry %+v", d)
	}
	ws, _ = Answer(id, "meeting", Reply{Min: 120}, at(11, 35)) // more than the absence: all of it
	if ws[0].Data["to_ms"] != at(11, 30).UnixMilli() {
		t.Fatalf("capped entry %+v", ws[0].Data)
	}
	if _, err := Answer(id, "meeting", Reply{Min: -5}, at(11, 35)); err == nil {
		t.Fatal("negative minutes accepted")
	}
}

func TestAnswerBreakOrIgnoreOnlyDismisses(t *testing.T) {
	id := AwayID(at(10, 0), at(10, 25))
	for _, c := range []string{"break", "ignore"} {
		ws, err := Answer(id, c, Reply{}, at(10, 30))
		if err != nil || len(ws) != 1 {
			t.Fatalf("%s: %+v %v", c, ws, err)
		}
		assertDismiss(t, ws[0], id, c)
	}
}

func TestAnswerEndOfDay(t *testing.T) {
	ws, err := Answer("eod:2026-12-10", "done", Reply{}, at(17, 5))
	if err != nil || len(ws) != 1 {
		t.Fatalf("%+v %v", ws, err)
	}
	assertDismiss(t, ws[0], "eod:2026-12-10", "done")
}

func TestAnswerUntaskedWithARule(t *testing.T) {
	ws, err := Answer("untasked:1", "rule", Reply{}, at(10, 30))
	if err != nil || len(ws) != 1 {
		t.Fatalf("%+v %v", ws, err)
	}
	assertDismiss(t, ws[0], "untasked:1", "rule")
}

func TestAnswerRejectsNonsense(t *testing.T) {
	for _, a := range [][2]string{{"away:1-2", "dance"}, {"away:x", "break"}, {"away:5-2", "break"}, {"lunch:1", "done"},
		{"eod:2026-12-10", "people"}, {"untasked:1", "task:not a key"}, {"long:1", "task:OPS-1"}, {"long:1", "rule"}, {"defer:1:3", "plan"},
		{"untasked:x", "task:OPS-1"}, {"untasked:99999999999999", "task:OPS-1"}} {
		if _, err := Answer(a[0], a[1], Reply{}, at(10, 30)); err == nil {
			t.Errorf("%v: no error", a)
		}
	}
}

func TestAnswerEventsPassTheSchema(t *testing.T) {
	ws, _ := Answer(AwayID(at(10, 0), at(10, 25)), "people", Reply{Note: "note"}, at(10, 30))
	more, _ := Answer(fmt.Sprintf("untasked:%d", at(10, 0).UnixMilli()), "task:OPS-1", Reply{}, at(10, 30))
	for _, w := range append(ws, more...) {
		e := event.Event{Source: w.Source, Kind: w.Kind, Data: w.Data}
		if err := event.Validate(&e); err != nil {
			t.Fatalf("%s.%s: %v", w.Source, w.Kind, err)
		}
	}
}

func TestAnswersKeepTheLatestChoiceAndItsTime(t *testing.T) {
	evs := []event.Event{
		{TS: at(11, 0), Source: "nudge", Kind: "dismiss", Data: map[string]any{"id": "drift:2026-12-10", "choice": "later"}},
		{TS: at(12, 0), Source: "nudge", Kind: "dismiss", Data: map[string]any{"id": "drift:2026-12-10", "choice": "fine"}},
		{TS: at(12, 1), Source: "manual", Kind: "stop", Data: map[string]any{}},
	}
	a := Answers(evs)
	if len(a) != 1 || a["drift:2026-12-10"] != (Answered{At: at(12, 0), Choice: "fine"}) {
		t.Fatalf("answers %+v", a)
	}
}

func TestAnswerUntaskedCreditsTheTicketUpToNow(t *testing.T) {
	id := fmt.Sprintf("untasked:%d", at(10, 0).UnixMilli())
	ws, err := Answer(id, "task:OPS-7", Reply{}, at(10, 40))
	if err != nil || len(ws) != 2 {
		t.Fatalf("%+v %v", ws, err)
	}
	d := ws[0].Data
	if d["from_ms"] != at(10, 0).UnixMilli() || d["to_ms"] != at(10, 40).UnixMilli() || d["task"] != "OPS-7" || d["label"] != "OPS-7" {
		t.Fatalf("entry %+v", d)
	}
	assertDismiss(t, ws[1], id, "task:OPS-7")
	if ws, _ := Answer(id, "ignore", Reply{}, at(10, 40)); len(ws) != 1 {
		t.Fatalf("ignore logs time: %+v", ws)
	}
}

func TestEffects(t *testing.T) {
	dismiss := func(id, choice string) event.Event {
		return event.Event{Source: "nudge", Kind: "dismiss", Data: map[string]any{"id": id, "choice": choice}}
	}
	cases := []struct {
		e    event.Event
		want Effect
		ok   bool
	}{
		{dismiss("defer:7:3", "drop"), Effect{7, "drop"}, true},
		{dismiss("defer:7:3", "first"), Effect{7, "first"}, true},
		{dismiss("stalled:9:2026-12-01", "plan"), Effect{9, "plan"}, true},
		{dismiss("defer:7:3", "keep"), Effect{}, false},
		{dismiss("defer:7:3", "plan"), Effect{}, false},
		{dismiss("eod:2026-12-10", "done"), Effect{}, false},
		{event.Event{Source: "manual", Kind: "stop", Data: map[string]any{"id": "defer:7:3", "choice": "drop"}}, Effect{}, false},
	}
	for _, c := range cases {
		if got, ok := EffectOf(c.e); got != c.want || ok != c.ok {
			t.Errorf("%v: %+v %v", c.e.Data, got, ok)
		}
	}
}

func assertDismiss(t *testing.T, w event.Wire, id, choice string) {
	t.Helper()
	if w.Source != "nudge" || w.Kind != "dismiss" || w.Data["id"] != id || w.Data["choice"] != choice {
		t.Fatalf("dismiss %+v", w)
	}
}
