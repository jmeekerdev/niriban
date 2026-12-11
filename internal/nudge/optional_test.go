package nudge

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

var opt = Config{AwayMin: 5 * time.Minute, AwayMax: time.Hour, Fresh: 30 * time.Minute,
	DayStart: 8 * time.Hour, DayEnd: 17 * time.Hour, Gap: 45 * time.Minute, Midday: 13 * time.Hour,
	Long: 2 * time.Hour, Untasked: 20 * time.Minute, StalledDays: 3}

// onTicket is a morning on OPS-1 from 9:00 with a brief look at chat.
func onTicket(now time.Time) Input {
	return Input{Now: now, Current: &Current{Label: "Ticket OPS-1", Task: "OPS-1"}, Segments: []attrib.Segment{
		seg(at(9, 0), at(10, 0), "Ticket OPS-1", "OPS-1"),
		seg(at(10, 0), at(10, 3), "App: Chat", ""),
		seg(at(10, 3), now, "Ticket OPS-1", "OPS-1"),
	}}
}

func only(t *testing.T, c Config, in Input) Prompt {
	t.Helper()
	ps := c.Prompts(in)
	if len(ps) != 1 {
		t.Fatalf("want one prompt, got %+v", ps)
	}
	return ps[0]
}

func none(t *testing.T, c Config, in Input, why string) {
	t.Helper()
	if ps := c.Prompts(in); len(ps) != 0 {
		t.Errorf("%s: prompts %+v", why, ps)
	}
}

func TestLongStretchCheckIn(t *testing.T) {
	p := only(t, opt, onTicket(at(11, 5)))
	if p.Kind != "long" || p.ID != fmt.Sprintf("long:%d", at(9, 0).UnixMilli()) || p.Sec != 125*60 ||
		p.Task.Key != "OPS-1" || !p.Shown.Equal(at(11, 5)) {
		t.Fatalf("prompt %+v", p)
	}
	if c := p.Choices[1]; c.ID != "fix" || c.Label != "No" || c.Open != "day" || c.Tip == "" {
		t.Fatalf("no: %+v", c)
	}
	none(t, opt, onTicket(at(10, 55)), "under two hours")

	in := onTicket(at(11, 5))
	in.Segments[1].End, in.Segments[2].Start = at(10, 10), at(10, 10)
	none(t, opt, in, "ten minutes elsewhere ends the stretch")

	c := opt
	c.Long = 0
	none(t, c, onTicket(at(11, 5)), "turned off")
}

func TestOptionalPromptsArePaced(t *testing.T) {
	id := fmt.Sprintf("long:%d", at(9, 0).UnixMilli())

	in := onTicket(at(11, 20))
	in.Answered = answered("away:1-2", at(10, 40), "break")
	none(t, opt, in, "within 45 minutes of the last answer")
	in.Now = at(11, 26)
	only(t, opt, in)

	in = onTicket(at(11, 20))
	in.Shown = map[string]time.Time{id: at(11, 5)}
	if p := only(t, opt, in); !p.Shown.Equal(at(11, 5)) {
		t.Fatalf("on screen since %v", p.Shown)
	}
	in.Now = at(11, 40)
	none(t, opt, in, "ignored for its 30 minutes")

	in.Answered = answered(id, at(11, 10), "later")
	in.Now = at(11, 50)
	none(t, opt, in, "snoozed, within 45 minutes")
	in.Now = at(11, 56)
	if p := only(t, opt, in); p.ID != id || !p.Shown.Equal(at(11, 56)) {
		t.Fatalf("snoozed prompt back %+v", p)
	}

	in = onTicket(at(11, 56))
	in.Answered = answered("drift:2026-12-10", at(9, 0), "today")
	none(t, opt, in, "not today")

	in = onTicket(at(17, 30))
	in.Segments[2].End = at(17, 30)
	none(t, opt, in, "after the work day")
}

func TestAnAbsencePromptComesFirst(t *testing.T) {
	in := onTicket(at(11, 5))
	in.Away = []attrib.Span{{Start: at(10, 40), End: at(11, 0)}}
	in.Segments = []attrib.Segment{seg(at(8, 0), at(10, 40), "Ticket OPS-1", "OPS-1"), seg(at(11, 0), at(11, 5), "Ticket OPS-1", "OPS-1")}
	if p := only(t, opt, in); p.Kind != "away" {
		t.Fatalf("prompt %+v", p)
	}
}

func mail(now time.Time, plan ...PlanTask) Input {
	return Input{Now: now, Current: &Current{Label: "App: Mail"},
		Segments: []attrib.Segment{seg(at(8, 30), at(9, 0), "Ticket OPS-3", "OPS-3"), seg(at(9, 0), now, "App: Mail", "")},
		Plan:     func() []PlanTask { return plan }}
}

func TestUntaskedCheckInOffersTickets(t *testing.T) {
	in := mail(at(9, 25), PlanTask{ID: 1, Key: "OPS-1"}, PlanTask{ID: 2, Title: "Ad hoc"}, PlanTask{ID: 4, Key: "OPS-4", Done: true})
	p := only(t, opt, in)
	if p.Kind != "untasked" || p.Sec != 25*60 || p.ID != fmt.Sprintf("untasked:%d", at(9, 0).UnixMilli()) {
		t.Fatalf("prompt %+v", p)
	}
	if p.Choices[0].ID != "task:OPS-1" || p.Choices[1].ID != "task:OPS-3" || p.Choices[2].ID != "fix" {
		t.Fatalf("choices %+v", p.Choices)
	}
	none(t, opt, mail(at(9, 15)), "under 20 minutes")

	in.Current.Manual = true
	none(t, opt, in, "a timer the user started")

	in = mail(at(9, 25))
	in.Segments = in.Segments[1:]
	none(t, opt, in, "no ticket to offer")

	in = mail(at(11, 0), PlanTask{ID: 1, Key: "OPS-1"})
	in.Answered = answered("untasked:1", at(9, 30), "ignore")
	none(t, opt, in, "not task work today")
}

func TestUntaskedCheckInOffersARuleForItsMainWindow(t *testing.T) {
	in := mail(at(9, 25), PlanTask{ID: 1, Key: "OPS-1"})
	if hasChoice(only(t, opt, in), "rule") {
		t.Error("a rule offered without a window to make it from")
	}
	wiki := attrib.Subject{AppID: "firefox", URL: "https://wiki.corp/ops/a b", Title: "Runbook"}
	in.Segments = append(in.Segments[:1],
		seen(seg(at(9, 0), at(9, 4), "Web: wiki.corp", ""), wiki),
		seen(seg(at(9, 4), at(9, 15), "App: Mail", ""), attrib.Subject{AppID: "thunderbird", Title: "Inbox"}),
		seen(seg(at(9, 15), at(9, 25), "Web: wiki.corp", ""), wiki))
	p := only(t, opt, in)
	want := Choice{ID: "rule", Label: "Make a rule", Open: "rules?app_id=firefox&label=Web%3A+wiki.corp&url=https%3A%2F%2Fwiki.corp%2Fops%2Fa+b",
		Tip: "Opens the rule editor with a rule for Web: wiki.corp; once saved it applies to this stretch too"}
	if i := slices.IndexFunc(p.Choices, func(c Choice) bool { return c.ID == "rule" }); i < 0 || p.Choices[i] != want {
		t.Fatalf("choices %+v", p.Choices)
	}
	if p.Choices[len(p.Choices)-1].ID != "today" {
		t.Errorf("put-off choices should stay last: %+v", p.Choices)
	}
}

func seen(s attrib.Segment, w attrib.Subject) attrib.Segment { s.Seen = w; return s }

func hasChoice(p Prompt, id string) bool {
	return slices.ContainsFunc(p.Choices, func(c Choice) bool { return c.ID == id })
}

func TestMiddayDrift(t *testing.T) {
	plan := []PlanTask{{ID: 1, Key: "OPS-1"}, {ID: 2, Key: "OPS-2"}, {ID: 3, Title: "Ad hoc"}}
	in := onTicket(at(13, 0))
	in.Segments = in.Segments[:1]
	in.Plan = func() []PlanTask { return plan }
	c := opt
	c.Long = 0
	p := only(t, c, in)
	if p.Kind != "drift" || p.ID != "drift:2026-12-10" || p.Count != 3 || p.Touched != 1 || p.Sec != 4*3600 {
		t.Fatalf("prompt %+v", p)
	}
	in.Now = at(12, 59)
	none(t, c, in, "before midday")
	c.DayEnd = 15 * time.Hour
	if p := only(t, c, in); p.Kind != "drift" {
		t.Fatalf("three hours before an early end %+v", p)
	}
	in.Now = at(13, 0)
	plan[1].Started, plan[2].Done = true, true
	none(t, c, in, "everything touched")
}

func TestDeferredTask(t *testing.T) {
	task := PlanTask{ID: 7, Key: "OPS-7", Title: "Rotate keys", Deferrals: 3}
	in := mail(at(8, 10), task)
	c := opt
	c.Untasked = 0
	p := only(t, c, in)
	if p.Kind != "defer" || p.ID != "defer:7:3" || p.Count != 3 || p.Task.ID != 7 || p.Task.Title != "Rotate keys" {
		t.Fatalf("prompt %+v", p)
	}
	for why, change := range map[string]func(*Input){
		"put off twice":     func(in *Input) { task.Deferrals = 2 },
		"kept two days ago": func(in *Input) { task.Deferrals = 5; in.Before = map[string]bool{"defer:7:3": true} },
		"worked on today":   func(in *Input) { in.Segments = append(in.Segments, seg(at(8, 0), at(8, 5), "x", "OPS-7")) },
	} {
		task.Deferrals = 3
		in := mail(at(8, 10))
		change(&in)
		in.Plan = func() []PlanTask { return []PlanTask{task} }
		none(t, c, in, why)
	}
	task.Deferrals = 6
	in = mail(at(8, 10), task)
	in.Before = map[string]bool{"defer:7:3": true}
	if p := only(t, c, in); p.ID != "defer:7:6" {
		t.Fatalf("asked again three deferrals on %+v", p)
	}
}

func TestStalledTicket(t *testing.T) {
	stale := []Stale{{ID: 9, Key: "OPS-9", Title: "Cert rotation", Last: day.AddDate(0, 0, -5).Add(15 * time.Hour)}}
	in := mail(at(8, 10))
	in.Stalled = func() []Stale { return stale }
	c := opt
	c.Untasked = 0
	p := only(t, c, in)
	if p.Kind != "stalled" || p.ID != "stalled:9:2026-12-05" || p.Count != 5 || p.Task.Key != "OPS-9" {
		t.Fatalf("prompt %+v", p)
	}
	in.Plan = func() []PlanTask { return []PlanTask{{ID: 9, Key: "OPS-9"}} }
	none(t, c, in, "on today's plan")
	in.Plan = nil
	stale[0].Last = day.AddDate(0, 0, -2)
	none(t, c, in, "two days")
}
