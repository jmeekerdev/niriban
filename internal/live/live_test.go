package live

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/nudge"
	"github.com/jmeekerdev/niriban/internal/remind"
)

var day = time.Date(2026, 12, 7, 0, 0, 0, 0, time.Local)

func at(h, m int) time.Time {
	return day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
}

func focus(t time.Time, app, title string) event.Event {
	return event.Event{TS: t, Source: "niri", Kind: "focus", Data: map[string]any{"app_id": app, "title": title, "pid": 100}}
}

// beats returns a heartbeat each minute in [from, to).
func beats(from, to time.Time) []event.Event {
	var evs []event.Event
	for t := from; t.Before(to); t = t.Add(time.Minute) {
		evs = append(evs, event.Event{TS: t, Source: "daemon", Kind: "heartbeat", Data: map[string]any{}})
	}
	return evs
}

func tracker(t *testing.T) *Tracker {
	opt, err := attrib.NewOptions(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	opt.Owner = 0
	return NewTracker(opt, 5*time.Minute)
}

func TestStateCurrentAndTotals(t *testing.T) {
	tr := tracker(t)
	tr.Add(beats(at(9, 0), at(10, 0))...)
	tr.Add(focus(at(9, 0), "foot", "zsh"), focus(at(9, 40), "Slack", "general"))

	s := tr.State(at(10, 0))
	if s.Day != "2026-12-07" {
		t.Fatalf("day %q", s.Day)
	}
	if s.Current == nil || s.Current.Label != "App: Slack" || !s.Current.Since.Equal(at(9, 40)) || s.Current.Sec != 20*60 {
		t.Fatalf("current %+v", s.Current)
	}
	if s.Today.TrackedSec != 3600 {
		t.Fatalf("tracked %d", s.Today.TrackedSec)
	}
	if len(s.Today.Contexts) != 2 || s.Today.Contexts[0] != (Total{"Terminal", 40 * 60}) {
		t.Fatalf("contexts %+v", s.Today.Contexts)
	}
	if len(s.Today.Tasks) != 1 || s.Today.Tasks[0].Name != "Unassigned" {
		t.Fatalf("tasks %+v", s.Today.Tasks)
	}
}

func TestStateAwayHasNoCurrent(t *testing.T) {
	tr := tracker(t)
	tr.Add(beats(at(9, 0), at(9, 30))...)
	tr.Add(focus(at(9, 0), "foot", "zsh"))
	s := tr.State(at(10, 0)) // last heartbeat 9:29, dead gap since
	if s.Current != nil {
		t.Fatalf("current %+v, want away", s.Current)
	}
	if s.Today.TrackedSec != 29*60 {
		t.Fatalf("tracked %d", s.Today.TrackedSec)
	}
}

func TestStateKeepsLookbackAndDropsOlder(t *testing.T) {
	tr := tracker(t)
	old := day.Add(-20 * time.Hour)
	tr.Add(focus(old, "Slack", "x"))
	tr.Add(focus(day.Add(-time.Hour), "foot", "zsh")) // carried over midnight by lookback
	tr.Add(beats(day.Add(-time.Hour), at(0, 30))...)
	s := tr.State(at(0, 30))
	if s.Today.TrackedSec != 30*60 || s.Current == nil || s.Current.Label != "Terminal" {
		t.Fatalf("state %+v current %+v", s.Today, s.Current)
	}
	if tr.Len() != 1+len(beats(day.Add(-time.Hour), at(0, 30))) {
		t.Fatalf("old event kept: %d events", tr.Len())
	}
}

func TestAddOutOfOrder(t *testing.T) {
	tr := tracker(t)
	tr.Add(beats(at(9, 0), at(9, 30))...)
	tr.Add(focus(at(9, 20), "Slack", "x"), focus(at(9, 0), "foot", "zsh"))
	s := tr.State(at(9, 30))
	if s.Current == nil || s.Current.Label != "App: Slack" || s.Today.Contexts[0] != (Total{"Terminal", 20 * 60}) {
		t.Fatalf("state %+v %+v", s.Current, s.Today.Contexts)
	}
}

func TestHubSendsLatestThenUpdates(t *testing.T) {
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(t.TempDir(), "s"), Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := NewHub()
	h.Publish(State{Day: "first"})
	go h.Serve(ctx, ln)

	conn, err := net.Dial("unix", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	r := bufio.NewScanner(conn)
	read := func() State {
		if !r.Scan() {
			t.Fatalf("no line: %v", r.Err())
		}
		var s State
		if err := json.Unmarshal(r.Bytes(), &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := read(); s.Day != "first" {
		t.Fatalf("got %q", s.Day)
	}
	h.Publish(State{Day: "first"}) // unchanged: not resent
	h.Publish(State{Day: "second"})
	if s := read(); s.Day != "second" {
		t.Fatalf("got %q", s.Day)
	}
}

func TestPublishIgnoresTimestampOnly(t *testing.T) {
	h := NewHub()
	if !h.Publish(State{At: at(9, 0), Day: "d"}) {
		t.Fatal("first publish skipped")
	}
	if h.Publish(State{At: at(9, 1), Day: "d"}) {
		t.Fatal("timestamp-only change was published")
	}
}

func TestStateMarksManualTimer(t *testing.T) {
	tr := tracker(t)
	tr.Add(beats(at(9, 0), at(9, 30))...)
	tr.Add(focus(at(9, 0), "foot", "zsh"),
		event.Event{TS: at(9, 10), Source: "manual", Kind: "start", Data: map[string]any{"label": "Planning"}})
	s := tr.State(at(10, 0)) // the timer keeps running through the dead gap
	if s.Current == nil || s.Current.Label != "Planning" || !s.Current.Manual || s.Current.Sec != 50*60 {
		t.Fatalf("current %+v", s.Current)
	}
}

func TestSubscribeGetsLatestThenStops(t *testing.T) {
	h := NewHub()
	h.Publish(State{Day: "2027-01-04"})
	lines, stop, ok := h.Subscribe()
	if !ok {
		t.Fatal("subscribe refused")
	}
	if l := <-lines; !strings.Contains(string(l), "2027-01-04") {
		t.Fatalf("first line %q", l)
	}
	stop()
	if _, open := <-lines; open {
		t.Fatal("channel still open after stop")
	}
}

func TestStateCarriesNudges(t *testing.T) {
	tr := tracker(t)
	asked := ""
	tr.Nudge(nudge.Config{AwayMin: 5 * time.Minute, AwayMax: time.Hour, Fresh: 30 * time.Minute,
		DayStart: 8 * time.Hour, DayEnd: 17 * time.Hour}, Sources{Plan: func(d string) []nudge.PlanTask {
		asked = d
		return []nudge.PlanTask{{ID: 1, Title: "a"}, {ID: 2, Title: "b"}, {ID: 3, Title: "c"}}
	}})
	tr.Add(beats(at(9, 0), at(17, 10))...)
	tr.Add(focus(at(9, 0), "foot", "zsh"),
		event.Event{TS: at(10, 0), Source: "idle", Kind: "start", Data: map[string]any{}},
		event.Event{TS: at(10, 25), Source: "idle", Kind: "end", Data: map[string]any{}})

	s := tr.State(at(10, 30))
	if len(s.Prompts) != 1 || s.Prompts[0].Kind != "away" || s.Prompts[0].Sec != 25*60 {
		t.Fatalf("prompts %+v", s.Prompts)
	}
	tr.Add(event.Event{TS: at(10, 31), Source: "nudge", Kind: "dismiss", Data: map[string]any{"id": s.Prompts[0].ID, "choice": "break"}})
	if s := tr.State(at(10, 32)); len(s.Prompts) != 0 {
		t.Fatalf("after answer: %+v", s.Prompts)
	}
	if s := tr.State(at(17, 5)); len(s.Prompts) != 1 || s.Prompts[0].Open != 3 || asked != "2026-12-07" {
		t.Fatalf("eod %+v (asked %q)", s.Prompts, asked)
	}
}

func TestOptionalPromptKeepsItsTurnThenStaysIgnored(t *testing.T) {
	tr := tracker(t)
	tr.Nudge(nudge.Config{Fresh: 30 * time.Minute, DayStart: 8 * time.Hour, DayEnd: 17 * time.Hour,
		Gap: 45 * time.Minute, Long: 2 * time.Hour}, Sources{})
	tr.Add(beats(at(9, 0), at(12, 0))...)
	tr.Add(event.Event{TS: at(9, 0), Source: "manual", Kind: "start", Data: map[string]any{"label": "Ticket OPS-1", "task": "OPS-1"}})

	first := tr.State(at(11, 1)).Prompts
	if len(first) != 1 || first[0].Kind != "long" || !first[0].Shown.Equal(at(11, 1)) {
		t.Fatalf("prompts %+v", first)
	}
	if p := tr.State(at(11, 20)).Prompts; len(p) != 1 || !p[0].Shown.Equal(at(11, 1)) {
		t.Fatalf("still showing %+v", p)
	}
	if p := tr.State(at(11, 40)).Prompts; len(p) != 0 {
		t.Fatalf("ignored, shown again: %+v", p)
	}
}

func TestNoNudgesUnlessEnabled(t *testing.T) {
	tr := tracker(t)
	tr.Add(beats(at(9, 0), at(17, 10))...)
	tr.Add(focus(at(9, 0), "foot", "zsh"))
	if s := tr.State(at(17, 5)); s.Prompts != nil {
		t.Fatalf("prompts %+v", s.Prompts)
	}
}

func TestStateCarriesGoalAndReminders(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "reminders.toml")
	s := remind.Defaults()
	s.GoalHours, s.BreakAfterMin = 7, 30
	s.Timed = []remind.Timed{{At: "16:00", Text: "Timesheet"}}
	remind.Save(path, s)
	e, err := remind.Open(path, filepath.Join(dir, "mem.json"))
	if err != nil {
		t.Fatal(err)
	}
	tr := tracker(t)
	tr.Remind(e)
	tr.Add(beats(at(9, 0), at(10, 0))...)
	tr.Add(focus(at(9, 0), "foot", "zsh"))
	for m := 0; m <= 35; m += 5 {
		tr.State(at(9, m))
	}
	st := tr.State(at(9, 36))
	if st.Reminders == nil || st.Reminders.GoalHours != 7 {
		t.Fatalf("reminders %+v", st.Reminders)
	}
	if len(st.Upcoming) != 1 || st.Upcoming[0].Text != "Timesheet" {
		t.Fatalf("upcoming %+v", st.Upcoming)
	}
	if len(st.Alerts) != 1 || st.Alerts[0].Kind != "break" {
		t.Fatalf("alerts %+v", st.Alerts)
	}
}

func TestHubMarksAttachedShell(t *testing.T) {
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(t.TempDir(), "s"), Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := NewHub()
	h.Publish(State{Day: "d"})
	go h.Serve(ctx, ln)
	lines, stop, _ := h.Subscribe()
	defer stop()
	next := func() State {
		select {
		case l := <-lines:
			var s State
			json.Unmarshal(l, &s)
			return s
		case <-time.After(2 * time.Second):
			t.Fatal("no line")
		}
		return State{}
	}
	if next().Shell {
		t.Fatal("no shell yet")
	}
	conn, err := net.Dial("unix", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	conn.Write([]byte("hello shell\n"))
	if !next().Shell {
		t.Fatal("shell should be marked once it says hello")
	}
	conn.Close()
	if next().Shell {
		t.Fatal("shell should be gone once it disconnects")
	}
}
