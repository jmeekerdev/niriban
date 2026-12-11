package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jmeekerdev/niriban/internal/remind"
)

func TestRemindersShowThenSet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reminders.toml")
	var out bytes.Buffer
	if err := reminders(nil, nil, &out, path); err != nil {
		t.Fatal(err)
	}
	var got struct {
		remind.Settings
		Saved bool `json:"saved"`
	}
	if json.Unmarshal(out.Bytes(), &got); got.Saved || got.GoalHours != 6 {
		t.Fatalf("got %s", out.String())
	}
	in := `{"goal_hours":8,"break_after_min":90,"break_repeat_min":20,"away_reset_min":5,"no_task_after_min":45,"timed":[]}`
	if err := reminders([]string{"set"}, strings.NewReader(in), &out, path); err != nil {
		t.Fatal(err)
	}
	if s, saved, _ := remind.Load(path); !saved || s.GoalHours != 8 {
		t.Fatalf("file has %+v", s)
	}
}

func TestRemindersSetRejectsBadInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reminders.toml")
	if err := reminders([]string{"set"}, strings.NewReader(`{"goal_hours":0}`), &bytes.Buffer{}, path); err == nil {
		t.Fatal("want an error")
	}
	if err := reminders([]string{"set"}, strings.NewReader(`{"goal_hours":6,"bogus":1}`), &bytes.Buffer{}, path); err == nil {
		t.Fatal("unknown fields should be refused")
	}
}

func TestRemindersSetTakesJSONAsAnArgument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reminders.toml")
	in := `{"goal_hours":5,"break_after_min":90,"break_repeat_min":20,"away_reset_min":5,"no_task_after_min":45}`
	if err := reminders([]string{"set", in}, strings.NewReader(""), &bytes.Buffer{}, path); err != nil {
		t.Fatal(err)
	}
	if s, _, _ := remind.Load(path); s.GoalHours != 5 {
		t.Fatalf("file has %+v", s)
	}
}
