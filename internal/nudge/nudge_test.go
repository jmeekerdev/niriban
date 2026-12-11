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

var cfg = Config{AwayMin: 5 * time.Minute, AwayMax: time.Hour, LockMin: time.Minute, Fresh: 30 * time.Minute,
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
		"answered":          func(in *Input) { in.Answered = answered(AwayID(at(10, 0), at(10, 25)), at(10, 26), "break") },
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

func TestEveryUnlockIsAsked(t *testing.T) {
	cases := map[string]attrib.Span{
		"short lock":         {Start: at(10, 22), End: at(10, 25)},
		"long meeting, lock": {Start: at(8, 30), End: at(10, 25)},
	}
	for name, a := range cases {
		in := back()
		in.Away = []attrib.Span{a}
		in.Locked = []attrib.Span{{Start: a.Start.Add(time.Minute), End: a.End}}
		in.Segments = []attrib.Segment{seg(at(8, 0), a.Start, "Ticket OPS-1", "OPS-1"), seg(a.End, at(10, 30), "App: Mail", "")}
		if p := cfg.Prompts(in); len(p) != 1 || !p[0].From.Equal(a.Start) || !p[0].To.Equal(a.End) {
			t.Errorf("%s: prompts %+v", name, p)
		}
	}
}

func TestUnlockPromptHeldBack(t *testing.T) {
	cases := map[string]func(*Input){
		"under a minute": func(in *Input) { in.Away[0].Start = at(10, 24).Add(30 * time.Second) },
		"turned off":     func(in *Input) {},
	}
	for name, change := range cases {
		in := back()
		in.Away[0].Start = at(10, 22)
		in.Locked = []attrib.Span{{Start: at(10, 22), End: at(10, 25)}}
		change(&in)
		c := cfg
		if name == "turned off" {
			c.LockMin = 0
		}
		if p := c.Prompts(in); len(p) != 0 {
			t.Errorf("%s: prompts %+v", name, p)
		}
	}
}

func TestPartlyLoggedAbsenceIsNotAskedAgain(t *testing.T) {
	in := back()
	in.Answered = answered(AwayID(at(10, 0), at(10, 25)), at(10, 26), "meeting")
	in.Segments = append(in.Segments, seg(at(10, 0), at(10, 10), "Meeting: Design review", "")) // 10 of the 25 minutes
	if p := cfg.Prompts(in); len(p) != 0 {
		t.Fatalf("prompts %+v", p)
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
	plan := []PlanTask{{ID: 1, Title: "a"}, {ID: 2, Title: "b"}, {ID: 3, Title: "c", Done: true}}
	in := Input{Now: at(17, 5), Current: &Current{Label: "App: Mail"}, Plan: func() []PlanTask { return plan }}
	p := cfg.Prompts(in)
	if len(p) != 1 || p[0].Kind != "eod" || p[0].ID != "eod:2026-12-10" || p[0].Open != 2 {
		t.Fatalf("prompts %+v", p)
	}
	in.Answered = answered("eod:2026-12-10", at(17, 6), "done")
	if p := cfg.Prompts(in); len(p) != 0 {
		t.Fatalf("dismissed: %+v", p)
	}
	in.Answered, plan = nil, plan[2:]
	if p := cfg.Prompts(in); len(p) != 0 {
		t.Fatalf("nothing open: %+v", p)
	}
}

func TestEndOfDayWaitsForTheEnd(t *testing.T) {
	in := Input{Now: at(16, 59), Current: &Current{Label: "App: Mail"},
		Plan: func() []PlanTask { return []PlanTask{{ID: 1, Title: "a"}} }}
	if p := cfg.Prompts(in); len(p) != 0 {
		t.Fatalf("prompts %+v", p)
	}
}

func answered(id string, t time.Time, choice string) map[string]Answered {
	return map[string]Answered{id: {At: t, Choice: choice}}
}

func TestQuietHoursHoldEverythingBack(t *testing.T) {
	c := cfg
	c.QuietStart, c.QuietEnd = 10*time.Hour, 11*time.Hour
	if p := c.Prompts(back()); len(p) != 0 {
		t.Fatalf("prompts in quiet hours %+v", p)
	}
}
