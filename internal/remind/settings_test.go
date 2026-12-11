package remind

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestLoadMissingGivesDefaults(t *testing.T) {
	s, saved, err := Load(filepath.Join(t.TempDir(), "reminders.toml"))
	if err != nil || saved || !reflect.DeepEqual(s, Defaults()) {
		t.Fatalf("got %+v saved=%v err=%v", s, saved, err)
	}
}

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reminders.toml")
	in := Settings{GoalHours: 7.5, BreakAfterMin: 60, BreakRepeatMin: 15, AwayResetMin: 10, NoTaskAfterMin: 0,
		Timed: []Timed{{At: "09:45", Text: "Standup", Days: []int{1, 2, 3, 4, 5}}, {At: "17:00", Text: "Wrap up", Action: "today"}}}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	out, saved, err := Load(path)
	if err != nil || !saved || !reflect.DeepEqual(out, in) {
		t.Fatalf("got %+v saved=%v err=%v", out, saved, err)
	}
}

func TestLoadFillsMissingKeysWithDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reminders.toml")
	os.WriteFile(path, []byte("daily_goal_hours = 5\n"), 0o600)
	s, _, err := Load(path)
	if err != nil || s.GoalHours != 5 || s.BreakAfterMin != Defaults().BreakAfterMin {
		t.Fatalf("got %+v err=%v", s, err)
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reminders.toml")
	os.WriteFile(path, []byte("goal = 5\n"), 0o600)
	if _, _, err := Load(path); err == nil || !strings.Contains(err.Error(), "goal") {
		t.Fatalf("got %v", err)
	}
}

func TestValidate(t *testing.T) {
	bad := map[string]func(*Settings){
		"daily_goal_hours":  func(s *Settings) { s.GoalHours = 0 },
		"break_after_min":   func(s *Settings) { s.BreakAfterMin = -1 },
		"break_repeat_min":  func(s *Settings) { s.BreakRepeatMin = 0 },
		"away_reset_min":    func(s *Settings) { s.AwayResetMin = -5 },
		"no_task_after_min": func(s *Settings) { s.NoTaskAfterMin = -1 },
		"HH:MM":             func(s *Settings) { s.Timed = []Timed{{At: "25:00", Text: "x"}} },
		"text":              func(s *Settings) { s.Timed = []Timed{{At: "09:00", Text: " "}} },
		"days":              func(s *Settings) { s.Timed = []Timed{{At: "09:00", Text: "x", Days: []int{7}}} },
		"action":            func(s *Settings) { s.Timed = []Timed{{At: "09:00", Text: "x", Action: "rm"}} },
	}
	for want, f := range bad {
		s := Defaults()
		f(&s)
		if err := s.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", want, err)
		}
	}
	if err := Defaults().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestEngineReloadsWhenTheFileChanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "reminders.toml")
	e, err := Open(path, filepath.Join(dir, "mem.json"))
	if err != nil {
		t.Fatal(err)
	}
	if changed, _ := e.Reload(); changed {
		t.Fatal("nothing changed yet")
	}
	s := Defaults()
	s.GoalHours = 4
	Save(path, s)
	future := time.Now().Add(time.Second)
	os.Chtimes(path, future, future)
	if changed, err := e.Reload(); !changed || err != nil || e.Settings().GoalHours != 4 {
		t.Fatalf("changed=%v err=%v goal=%v", changed, err, e.Settings().GoalHours)
	}
}

func TestEngineKeepsMemoryAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "reminders.toml")
	s := Defaults()
	s.Timed = []Timed{{At: "09:00", Text: "Plan"}}
	Save(path, s)
	e, _ := Open(path, filepath.Join(dir, "mem.json"))
	if as := e.Step(at(9, 0), nil); len(as) != 1 {
		t.Fatalf("got %+v", as)
	}
	e2, _ := Open(path, filepath.Join(dir, "mem.json"))
	if as := e2.Step(at(9, 1), nil); len(as) != 1 {
		t.Fatalf("the recent alert should carry over and not fire twice, got %+v", as)
	}
}
