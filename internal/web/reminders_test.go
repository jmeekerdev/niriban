package web

import (
	"path/filepath"
	"testing"

	"github.com/jmeekerdev/niriban/internal/remind"
)

func withReminders(t *testing.T, r *rig) *int {
	dir := t.TempDir()
	e, err := remind.Open(filepath.Join(dir, "reminders.toml"), filepath.Join(dir, "mem.json"))
	if err != nil {
		t.Fatal(err)
	}
	refreshed := 0
	r.srv.Reminders, r.srv.OnRules = e, func() { refreshed++ }
	return &refreshed
}

func TestRemindersGetAndSave(t *testing.T) {
	r := newRig(t)
	refreshed := withReminders(t, r)
	var got struct {
		remind.Settings
		Saved bool `json:"saved"`
	}
	if c := r.do(t, "GET", "/api/reminders", "", &got); c != 200 || got.GoalHours != 6 || got.Saved {
		t.Fatalf("code %d got %+v", c, got)
	}
	body := `{"goal_hours":7.5,"break_after_min":60,"break_repeat_min":10,"away_reset_min":5,"no_task_after_min":0,
		"timed":[{"at":"09:45","text":"Standup","days":[1,2,3,4,5]}]}`
	if c := r.do(t, "PUT", "/api/reminders", body, nil); c != 204 {
		t.Fatalf("save code %d", c)
	}
	if s := r.srv.Reminders.Settings(); s.GoalHours != 7.5 || len(s.Timed) != 1 || s.Timed[0].Text != "Standup" {
		t.Fatalf("engine has %+v", s)
	}
	if *refreshed != 1 {
		t.Fatal("the state should be republished")
	}
	r.do(t, "GET", "/api/reminders", "", &got)
	if !got.Saved {
		t.Fatal("should be saved now")
	}
}

func TestRemindersRejectsBadSettings(t *testing.T) {
	r := newRig(t)
	withReminders(t, r)
	if c := r.do(t, "PUT", "/api/reminders", `{"goal_hours":0,"break_repeat_min":5}`, nil); c != 400 {
		t.Fatalf("code %d", c)
	}
	if r.srv.Reminders.Settings().GoalHours != 6 {
		t.Fatal("bad settings were applied")
	}
}

func TestStartTimerEmitsManualStart(t *testing.T) {
	r := newRig(t)
	if c := r.do(t, "POST", "/api/timer/start", `{"label":" Design review ","task":"ops-2","meeting":true}`, nil); c != 204 {
		t.Fatalf("code %d", c)
	}
	w := r.sent[len(r.sent)-1]
	if w.Source != "manual" || w.Kind != "start" || w.Data["label"] != "Design review" || w.Data["task"] != "OPS-2" || w.Data["meeting"] != true {
		t.Fatalf("sent %+v", w)
	}
	if c := r.do(t, "POST", "/api/timer/start", `{"label":" "}`, nil); c != 400 {
		t.Fatalf("empty start code %d", c)
	}
}
