package remind

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func at(h, m int) time.Time { return time.Date(2026, 12, 8, h, m, 0, 0, time.Local) } // a Tuesday

func working(task string) *Activity { return &Activity{Label: "Terminal: x", Tasked: task != ""} }

type step struct {
	now time.Time
	a   *Activity
}

// run steps a fresh memory through each moment and lists what fired as "H:MM kind".
func run(steps []step, s Settings) []string {
	var m Memory
	var fired []string
	for _, st := range steps {
		for _, a := range m.Step(st.now, s, st.a) {
			fired = append(fired, fmt.Sprintf("%d:%02d %s", st.now.Hour(), st.now.Minute(), a.Kind))
		}
	}
	return fired
}

func minutes(from, to int, act func(int) *Activity) []step {
	var out []step
	for t := from; t <= to; t += 5 {
		out = append(out, step{at(9, t), act(t)})
	}
	return out
}

func always(a *Activity) func(int) *Activity { return func(int) *Activity { return a } }

func TestBreakAfterContinuousWorkThenRepeats(t *testing.T) {
	got := run(minutes(0, 140, always(working("OPS-1"))), Defaults())
	want := []string{"10:30 break", "10:50 break", "11:10 break"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestLongAwayResetsTheBreakClock(t *testing.T) {
	got := run(minutes(0, 140, func(m int) *Activity {
		if m >= 60 && m < 70 {
			return nil
		}
		return working("OPS-1")
	}), Defaults())
	if len(got) != 0 {
		t.Fatalf("the clock restarts at 10:10, got %v", got)
	}
}

func TestShortAwayKeepsTheBreakClock(t *testing.T) {
	got := run(minutes(0, 95, func(m int) *Activity {
		if m == 30 {
			return nil
		}
		return working("OPS-1")
	}), Defaults())
	if !slices.Equal(got, []string{"10:30 break"}) {
		t.Fatalf("got %v", got)
	}
}

func TestUnseenGapCountsAsABreak(t *testing.T) {
	steps := append(minutes(0, 80, always(working("OPS-1"))), step{at(10, 40), working("OPS-1")}, step{at(11, 0), working("OPS-1")})
	if got := run(steps, Defaults()); len(got) != 0 {
		t.Fatalf("a suspend gap should reset, got %v", got)
	}
}

func TestNoTaskAfterAWhileButNotInMeetings(t *testing.T) {
	s := Defaults()
	s.BreakAfterMin = 0
	if got := run(minutes(0, 50, always(working(""))), s); !slices.Equal(got, []string{"9:45 notask"}) {
		t.Fatalf("got %v", got)
	}
	meeting := &Activity{Label: "Meet", Tasked: true}
	if got := run(minutes(0, 50, always(meeting)), s); len(got) != 0 {
		t.Fatalf("meetings count as tasked, got %v", got)
	}
	if got := run(minutes(0, 50, func(m int) *Activity { return working(map[bool]string{true: "", false: "OPS-2"}[m < 30]) }), s); len(got) != 0 {
		t.Fatalf("a task at 9:30 should reset, got %v", got)
	}
}

func TestNoTaskNamesTheContextAndOpensToday(t *testing.T) {
	s := Settings{NoTaskAfterMin: 5}
	var m Memory
	m.Step(at(9, 0), s, working(""))
	as := m.Step(at(9, 5), s, working(""))
	if len(as) != 1 || !strings.Contains(as[0].Body, "Terminal: x") || as[0].Action != "today" {
		t.Fatalf("got %+v", as)
	}
}

func TestTimedFiresOnceOnItsDaysEvenALittleLate(t *testing.T) {
	s := Settings{Timed: []Timed{{At: "09:45", Text: "Standup", Days: []int{1, 2, 3, 4, 5}}, {At: "09:50", Text: "Weekend", Days: []int{0, 6}}}}
	got := run([]step{{at(9, 44), nil}, {at(9, 47), nil}, {at(9, 52), nil}}, s)
	if !slices.Equal(got, []string{"9:47 timed"}) {
		t.Fatalf("got %v", got)
	}
	if got := run([]step{{at(10, 30), nil}}, s); len(got) != 0 {
		t.Fatalf("missed reminders are not replayed much later, got %v", got)
	}
}

func TestTimedCarriesTextAndAction(t *testing.T) {
	var m Memory
	as := m.Step(at(17, 0), Settings{Timed: []Timed{{At: "17:00", Text: "Wrap up", Action: "today"}}}, nil)
	if len(as) != 1 || as[0].Body != "Wrap up" || as[0].Action != "today" || as[0].Title != "Reminder" {
		t.Fatalf("got %+v", as)
	}
}

func TestTimedFiresAgainTheNextDay(t *testing.T) {
	s := Settings{Timed: []Timed{{At: "09:00", Text: "Plan"}}}
	var m Memory
	m.Step(at(9, 0), s, nil)
	if as := m.Step(at(9, 0).AddDate(0, 0, 1), s, nil); len(as) != 1 {
		t.Fatalf("got %+v", as)
	}
}

func TestRecentKeepsAlertsForAWhile(t *testing.T) {
	s := Settings{Timed: []Timed{{At: "09:00", Text: "Plan"}}}
	var m Memory
	m.Step(at(9, 0), s, nil)
	if r := m.Recent(at(9, 10)); len(r) != 1 || r[0].ID == "" || !r[0].At.Equal(at(9, 0)) {
		t.Fatalf("got %+v", r)
	}
	m.Step(at(9, 30), s, nil)
	if r := m.Recent(at(9, 30)); len(r) != 0 {
		t.Fatalf("should have expired, got %+v", r)
	}
}

func TestAlertIDsAreDistinct(t *testing.T) {
	s := Settings{Timed: []Timed{{At: "09:00", Text: "A"}, {At: "09:00", Text: "B"}}}
	var m Memory
	as := m.Step(at(9, 0), s, nil)
	if len(as) != 2 || as[0].ID == as[1].ID {
		t.Fatalf("got %+v", as)
	}
}

func TestUpcomingListsTodaysLaterRemindersInOrder(t *testing.T) {
	timed := []Timed{
		{At: "16:00", Text: "Timesheet"},
		{At: "09:45", Text: "Standup", Days: []int{1, 2, 3, 4, 5}},
		{At: "13:30", Text: "Review", Days: []int{0}},
		{At: "08:00", Text: "Already gone"},
	}
	texts := func(ts []Timed) (out []string) {
		for _, t := range ts {
			out = append(out, t.Text)
		}
		return out
	}
	want := []string{"Standup", "Timesheet"}
	if got := texts(Upcoming(at(9, 0), timed)); !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
	if got := texts(Upcoming(at(9, 45), timed)); !slices.Equal(got, want) {
		t.Fatalf("a reminder this minute still counts, got %v", got)
	}
}
