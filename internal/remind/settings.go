package remind

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/BurntSushi/toml"
)

// Settings are the daily goal and reminder rules, kept in reminders.toml beside config.toml.
type Settings struct {
	GoalHours      float64 `toml:"daily_goal_hours" json:"goal_hours"`
	BreakAfterMin  int     `toml:"break_after_min" json:"break_after_min"` // continuous work before a break reminder; 0 turns it off
	BreakRepeatMin int     `toml:"break_repeat_min" json:"break_repeat_min"`
	AwayResetMin   int     `toml:"away_reset_min" json:"away_reset_min"`       // away this long counts as a break
	NoTaskAfterMin int     `toml:"no_task_after_min" json:"no_task_after_min"` // working this long with no task; 0 turns it off
	Timed          []Timed `toml:"timed" json:"timed"`
}

// Timed is a reminder at a time of day, on the given weekdays (Sunday = 0; none means every day).
type Timed struct {
	At     string `toml:"at" json:"at"` // HH:MM
	Text   string `toml:"text" json:"text"`
	Days   []int  `toml:"days,omitempty" json:"days,omitempty"`
	Action string `toml:"action,omitempty" json:"action,omitempty"` // "today" offers the day's plan
}

func Defaults() Settings {
	return Settings{GoalHours: 6, BreakAfterMin: 90, BreakRepeatMin: 20, AwayResetMin: 5, NoTaskAfterMin: 45, Timed: []Timed{}}
}

// FileFor is the reminders file beside a config file.
func FileFor(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "reminders.toml")
}

// Validate rejects settings the reminders can't run with.
func (s Settings) Validate() error {
	switch {
	case s.GoalHours <= 0 || s.GoalHours > 24:
		return errors.New("daily_goal_hours must be more than 0 and at most 24")
	case s.BreakAfterMin < 0:
		return errors.New("break_after_min must not be negative")
	case s.BreakRepeatMin < 1:
		return errors.New("break_repeat_min must be at least 1")
	case s.AwayResetMin < 0:
		return errors.New("away_reset_min must not be negative")
	case s.NoTaskAfterMin < 0:
		return errors.New("no_task_after_min must not be negative")
	}
	for _, r := range s.Timed {
		if _, _, ok := clock(r.At); !ok {
			return fmt.Errorf("timed reminder %q: at must be HH:MM", r.At)
		}
		if strings.TrimSpace(r.Text) == "" {
			return fmt.Errorf("timed reminder at %s: text is empty", r.At)
		}
		for _, d := range r.Days {
			if d < 0 || d > 6 {
				return fmt.Errorf("timed reminder at %s: days run 0 (Sunday) to 6", r.At)
			}
		}
		if r.Action != "" && r.Action != "today" {
			return fmt.Errorf("timed reminder at %s: action must be empty or \"today\"", r.At)
		}
	}
	return nil
}

// Load reads the settings; a missing file gives the defaults and saved false.
func Load(path string) (s Settings, saved bool, err error) {
	s = Defaults()
	md, err := toml.DecodeFile(path, &s)
	if errors.Is(err, fs.ErrNotExist) {
		return Defaults(), false, nil
	}
	if err != nil {
		return Defaults(), true, fmt.Errorf("reminders %s: %w", path, err)
	}
	if undec := md.Undecoded(); len(undec) > 0 {
		return Defaults(), true, fmt.Errorf("reminders %s: unknown keys %v", path, undec)
	}
	if s.Timed == nil {
		s.Timed = []Timed{}
	}
	if err := s.Validate(); err != nil {
		return Defaults(), true, fmt.Errorf("reminders %s: %w", path, err)
	}
	return s, true, nil
}

const header = "# niriban's daily goal and reminders, edited by the web UI and niriban-shell; hand edits apply at once.\n\n"

// Save checks and replaces the settings file.
func Save(path string, s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	buf := bytes.NewBufferString(header)
	if err := toml.NewEncoder(buf).Encode(s); err != nil {
		return err
	}
	return writeAtomic(path, buf.Bytes())
}

func writeAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-"+filepath.Base(path))
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Engine holds the live settings and memory, reloading the file when it changes and saving the memory.
type Engine struct {
	path, memPath string

	mu    sync.Mutex
	set   Settings
	mtime time.Time
	mem   Memory
	saved []byte
}

// Open loads the settings and the memory; a bad settings file is reported and the defaults used.
func Open(path, memPath string) (*Engine, error) {
	e := &Engine{path: path, memPath: memPath}
	if b, err := os.ReadFile(memPath); err == nil {
		json.Unmarshal(b, &e.mem)
		e.saved = b
	}
	e.set = Defaults()
	_, err := e.Reload()
	return e, err
}

// Reload rereads the settings file if its modification time moved; changed is true when it did.
func (e *Engine) Reload() (changed bool, err error) {
	var mtime time.Time
	if fi, err := os.Stat(e.path); err == nil {
		mtime = fi.ModTime()
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if mtime.Equal(e.mtime) {
		return false, nil
	}
	e.mtime = mtime
	s, _, err := Load(e.path)
	if err != nil {
		return false, err // keep the last good settings
	}
	e.set = s
	return true, nil
}

// Settings returns the live settings.
func (e *Engine) Settings() Settings {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.set
}

// Saved reports whether the settings file exists.
func (e *Engine) Saved() bool {
	_, err := os.Stat(e.path)
	return err == nil
}

// Save writes new settings and uses them at once.
func (e *Engine) Save(s Settings) error {
	if s.Timed == nil {
		s.Timed = []Timed{}
	}
	if err := Save(e.path, s); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.set = s
	if fi, err := os.Stat(e.path); err == nil {
		e.mtime = fi.ModTime()
	}
	return nil
}

// Step advances the reminders to now and returns the recent alerts, the ones just fired included.
func (e *Engine) Step(now time.Time, a *Activity) []Alert {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.mem.Step(now, e.set, a)
	if b, err := json.Marshal(e.mem); err == nil && !bytes.Equal(b, e.saved) && e.memPath != "" {
		if writeAtomic(e.memPath, b) == nil {
			e.saved = b
		}
	}
	return e.mem.Recent(now)
}
