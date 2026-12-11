// Package remind decides when to remind the user to take a break, pick a task, or do something at a set time.
package remind

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Activity is what is being credited right now; nil while away.
type Activity struct {
	Label  string
	Tasked bool // a task or a meeting
}

// Alert is one reminder that fired.
type Alert struct {
	ID     string    `json:"id"`
	Kind   string    `json:"kind"` // break, notask or timed
	Title  string    `json:"title"`
	Body   string    `json:"body"`
	Action string    `json:"action,omitempty"` // "today": offer to open the day's plan
	At     time.Time `json:"at"`
}

const (
	lateWindow = 30 * time.Minute // a timed reminder still fires this late, e.g. after a suspend
	alertTTL   = 15 * time.Minute // how long a fired alert stays in the state
	gapSlack   = 2 * time.Minute
)

// Memory is what reminders remember between steps; it is saved so a restart doesn't repeat them.
type Memory struct {
	ActiveSince time.Time       `json:"active_since"`
	AwaySince   time.Time       `json:"away_since"`
	LastActive  time.Time       `json:"last_active"`
	BreakAt     time.Time       `json:"break_at"`
	NoTaskSince time.Time       `json:"no_task_since"`
	Fired       map[string]bool `json:"fired"` // timed reminders fired today, by day, time and text
	Alerts      []Alert         `json:"alerts"`
}

// Step advances the memory to now and returns the reminders that fire.
func (m *Memory) Step(now time.Time, s Settings, a *Activity) []Alert {
	var fired []Alert
	if a == nil {
		if m.AwaySince.IsZero() {
			m.AwaySince = now
		}
	} else {
		fired = m.activity(now, s, a)
	}
	fired = append(fired, m.timed(now, s)...)
	m.Alerts = append(slices.DeleteFunc(m.Alerts, func(x Alert) bool { return now.Sub(x.At) >= alertTTL }), fired...)
	return fired
}

// Recent lists the alerts fired in the last alertTTL, oldest first.
func (m *Memory) Recent(now time.Time) []Alert {
	return slices.DeleteFunc(slices.Clone(m.Alerts), func(x Alert) bool { return now.Sub(x.At) >= alertTTL })
}

func (m *Memory) activity(now time.Time, s Settings, a *Activity) []Alert {
	var fired []Alert
	// Away longer than AwayResetMin, seen or as an unseen gap such as a suspend, counts as a break.
	reset := mins(s.AwayResetMin)
	if m.ActiveSince.IsZero() || (!m.AwaySince.IsZero() && now.Sub(m.AwaySince) > reset) ||
		(m.AwaySince.IsZero() && now.Sub(m.LastActive) > reset+gapSlack) {
		m.ActiveSince, m.BreakAt = now, time.Time{}
	}
	m.AwaySince, m.LastActive = time.Time{}, now
	worked := now.Sub(m.ActiveSince)
	if s.BreakAfterMin > 0 && worked >= mins(s.BreakAfterMin) && (m.BreakAt.IsZero() || now.Sub(m.BreakAt) >= mins(s.BreakRepeatMin)) {
		m.BreakAt = now
		fired = append(fired, alert(now, "break", "Time for a break", fmt.Sprintf("You've been at it for %d minutes.", int(worked.Round(time.Minute)/time.Minute)), ""))
	}
	if a.Tasked {
		m.NoTaskSince = time.Time{}
		return fired
	}
	if m.NoTaskSince.IsZero() {
		m.NoTaskSince = now
	}
	if s.NoTaskAfterMin > 0 && now.Sub(m.NoTaskSince) >= mins(s.NoTaskAfterMin) {
		m.NoTaskSince = now
		fired = append(fired, alert(now, "notask", "No task", fmt.Sprintf("%s has had no task for %d minutes.", a.Label, s.NoTaskAfterMin), "today"))
	}
	return fired
}

func (m *Memory) timed(now time.Time, s Settings) []Alert {
	today := now.Format(time.DateOnly)
	maps.DeleteFunc(m.Fired, func(k string, _ bool) bool { return !strings.HasPrefix(k, today) })
	if m.Fired == nil {
		m.Fired = map[string]bool{}
	}
	var fired []Alert
	for _, r := range s.Timed {
		due, ok := r.on(now)
		key := today + " " + r.At + " " + r.Text
		if !ok || now.Before(due) || now.Sub(due) > lateWindow || m.Fired[key] {
			continue
		}
		m.Fired[key] = true
		a := alert(now, "timed", "Reminder", r.Text, r.Action)
		a.ID += "-" + r.At + "-" + fmt.Sprint(len(fired))
		fired = append(fired, a)
	}
	return fired
}

// on is when r is due on now's day, false when it doesn't run that day or can't be read.
func (r Timed) on(now time.Time) (time.Time, bool) {
	h, m, ok := clock(r.At)
	if !ok || (len(r.Days) > 0 && !slices.Contains(r.Days, int(now.Weekday()))) {
		return time.Time{}, false
	}
	return time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location()), true
}

// Upcoming lists today's timed reminders not yet past (this very minute still counts), soonest first.
func Upcoming(now time.Time, timed []Timed) []Timed {
	minute := now.Truncate(time.Minute)
	var out []Timed
	for _, r := range timed {
		if due, ok := r.on(now); ok && !due.Before(minute) {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b Timed) int { return strings.Compare(pad(a.At), pad(b.At)) })
	return out
}

func alert(now time.Time, kind, title, body, action string) Alert {
	return Alert{ID: fmt.Sprintf("%s-%d", kind, now.Unix()), Kind: kind, Title: title, Body: body, Action: action, At: now}
}

func mins(n int) time.Duration { return time.Duration(n) * time.Minute }

// clock reads "H:MM" or "HH:MM".
func clock(at string) (h, m int, ok bool) {
	if _, err := fmt.Sscanf(at, "%d:%d", &h, &m); err != nil || len(at) < 4 || at[len(at)-3] != ':' {
		return 0, 0, false
	}
	return h, m, h >= 0 && h < 24 && m >= 0 && m < 60
}

func pad(at string) string {
	if len(at) == 4 {
		return "0" + at
	}
	return at
}
