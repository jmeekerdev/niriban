package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jmeekerdev/niriban/internal/live"
)

func TestMonthPrintsOnlyDaysWithTime(t *testing.T) {
	m := live.Month{Month: "2026-12", Days: []live.MonthDay{
		{WeekDay: live.WeekDay{Day: "2026-12-01", TrackedSec: 7500, MeetingSec: 1800}, Tasks: []live.Total{{Name: "OPS-1", Sec: 3600}}},
		{WeekDay: live.WeekDay{Day: "2026-12-02"}},
		{WeekDay: live.WeekDay{Day: "2026-12-03", TrackedSec: 600}, Contexts: []live.Total{{Name: "Web: wiki", Sec: 600}}},
	}}
	var b bytes.Buffer
	writeMonth(&b, m)
	out := b.String()
	for _, want := range []string{"December 2026", "Tue 01", "2h05m", "30m", "OPS-1", "Thu 03", "Web: wiki", "2h15m"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Wed 02") {
		t.Errorf("empty day printed:\n%s", out)
	}
	b.Reset()
	writeMonth(&b, live.Month{Month: "2026-11"})
	if !strings.Contains(b.String(), "nothing recorded") {
		t.Errorf("got %q", b.String())
	}
}

func TestWebViewOpensADate(t *testing.T) {
	var opened string
	d := webDeps{addr: "a", token: func() (string, error) { return "tok", nil }, open: func(url string) error { opened = url; return nil }}
	if err := webRun(d, []string{"-open", "-view", "day/2026-12-01"}); err != nil || opened != "http://a/login?t=tok#day/2026-12-01" {
		t.Fatalf("%v %q", err, opened)
	}
	for _, v := range []string{"day/nope", "board/2026-12-01", "day/"} {
		if err := webRun(d, []string{"-view", v}); err == nil {
			t.Errorf("view %q accepted", v)
		}
	}
}
