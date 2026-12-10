package nudge

import (
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

var day = time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)

func at(h, m int) time.Time {
	return day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
}

var cfg = Config{AwayMin: 5 * time.Minute, AwayMax: time.Hour, Fresh: 30 * time.Minute,
	DayStart: 8 * time.Hour, DayEnd: 17 * time.Hour}

func seg(from, to time.Time, label, task string) attrib.Segment {
	return attrib.Segment{Start: from, End: to, Context: attrib.Context{Label: label, Task: task}}
}

// back is a morning on OPS-1, away 10:00–10:25, then back on mail.
func back() Input {
	return Input{
		Now:      at(10, 30),
		Current:  &Current{Label: "App: Mail"},
		Away:     []attrib.Span{{Start: at(10, 0), End: at(10, 25)}},
		Segments: []attrib.Segment{seg(at(9, 0), at(10, 0), "Ticket OPS-1", "OPS-1"), seg(at(10, 25), at(10, 30), "App: Mail", "")},
	}
}

func TestAwayPromptOnReturnWithResume(t *testing.T) {
	ps := cfg.Prompts(back())
	if len(ps) != 1 {
		t.Fatalf("prompts %+v", ps)
	}
	p := ps[0]
	if p.Kind != "away" || !p.From.Equal(at(10, 0)) || !p.To.Equal(at(10, 25)) || p.Sec != 25*60 {
		t.Fatalf("prompt %+v", p)
	}
	if p.Resume == nil || p.Resume.Task != "OPS-1" || p.Resume.Sec != 3600 {
		t.Fatalf("resume %+v", p.Resume)
	}
	if id := AwayID(at(10, 0), at(10, 25)); p.ID != id {
		t.Fatalf("id %q, want %q", p.ID, id)
	}
}

func TestNoResumeWhenAlreadyBackOnIt(t *testing.T) {
	in := back()
	in.Current = &Current{Label: "Ticket OPS-1", Task: "OPS-1"}
	if p := cfg.Prompts(in); len(p) != 1 || p[0].Resume != nil {
		t.Fatalf("prompts %+v", p)
	}
}

func TestAwayPromptHeldBack(t *testing.T) {
	cases := map[string]func(*Input){
		"still away":        func(in *Input) { in.Current = nil },
		"in a meeting":      func(in *Input) { in.Current.Meeting = true },
		"too short":         func(in *Input) { in.Away[0].Start = at(10, 21) },
		"too long":          func(in *Input) { in.Away[0].Start = at(9, 20) },
		"stale":             func(in *Input) { in.Now = at(11, 0) },
		"before the day":    func(in *Input) { in.Away[0] = attrib.Span{Start: at(7, 30), End: at(7, 55)}; in.Now = at(8, 0) },
		"answered":          func(in *Input) { in.Dismissed = map[string]bool{AwayID(at(10, 0), at(10, 25)): true} },
		"credited (a call)": func(in *Input) { in.Segments = append(in.Segments, seg(at(10, 0), at(10, 25), "Meeting", "")) },
	}
	for name, change := range cases {
		in := back()
		change(&in)
		if p := cfg.Prompts(in); len(p) != 0 {
			t.Errorf("%s: prompts %+v", name, p)
		}
	}
}

func TestAwayPromptCoversOnlyTheUncreditedPart(t *testing.T) {
	in := back()
	in.Segments = append(in.Segments, seg(at(10, 0), at(10, 5), "Meeting", "")) // the call ran on a little
	p := cfg.Prompts(in)
	if len(p) != 1 || !p[0].From.Equal(at(10, 5)) || p[0].Sec != 20*60 {
		t.Fatalf("prompts %+v", p)
	}
}

func TestEndOfDayReview(t *testing.T) {
	open := 2
	in := Input{Now: at(17, 5), Current: &Current{Label: "App: Mail"}, OpenPlan: func() int { return open }}
	p := cfg.Prompts(in)
	if len(p) != 1 || p[0].Kind != "eod" || p[0].ID != "eod:2026-12-10" || p[0].Open != 2 {
		t.Fatalf("prompts %+v", p)
	}
	in.Dismissed = map[string]bool{"eod:2026-12-10": true}
	if p := cfg.Prompts(in); len(p) != 0 {
		t.Fatalf("dismissed: %+v", p)
	}
	in.Dismissed, open = nil, 0
	if p := cfg.Prompts(in); len(p) != 0 {
		t.Fatalf("nothing open: %+v", p)
	}
}

func TestEndOfDayWaitsForTheEndAndAsksNoStoreBefore(t *testing.T) {
	in := Input{Now: at(16, 59), Current: &Current{Label: "App: Mail"},
		OpenPlan: func() int { t.Fatal("asked the store before the end of the day"); return 0 }}
	if p := cfg.Prompts(in); len(p) != 0 {
		t.Fatalf("prompts %+v", p)
	}
}
