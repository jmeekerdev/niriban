package niri

import (
	"strings"
	"time"
	"unicode"
)

// Debouncer decides when a focus snapshot is worth recording.
// Window or workspace changes are emitted immediately; title-only changes at most once per Delay.
type Debouncer struct {
	Delay    time.Duration
	last     *Focus
	lastAt   time.Time
	started  bool
	pending  *Focus
	deadline time.Time
}

// Observe takes the latest focus and returns (focus, true) if it should be recorded now.
func (d *Debouncer) Observe(f *Focus, now time.Time) (*Focus, bool) {
	if d.started && sameFocus(d.last, f) {
		d.pending = nil
		return nil, false
	}
	if !d.started || significant(d.last, f) || now.Sub(d.lastAt) >= d.Delay {
		return d.emit(f, now), true
	}
	d.pending = f
	d.deadline = d.lastAt.Add(d.Delay)
	return nil, false
}

// Tick flushes a pending title change once its deadline has passed.
func (d *Debouncer) Tick(now time.Time) (*Focus, bool) {
	if d.pending == nil || now.Before(d.deadline) {
		return nil, false
	}
	return d.emit(d.pending, now), true
}

// Deadline reports when Tick next needs calling, if a change is pending.
func (d *Debouncer) Deadline() (time.Time, bool) {
	return d.deadline, d.pending != nil
}

func (d *Debouncer) emit(f *Focus, now time.Time) *Focus {
	d.started = true
	d.last = f
	d.lastAt = now
	d.pending = nil
	return f
}

func significant(a, b *Focus) bool {
	if a == nil || b == nil {
		return a != b
	}
	return a.WindowID != b.WindowID || a.WorkspaceID != b.WorkspaceID ||
		a.WorkspaceName != b.WorkspaceName || a.Floating != b.Floating
}

func sameFocus(a, b *Focus) bool {
	if significant(a, b) {
		return false
	}
	if a == nil {
		return true
	}
	return TitleKey(a.Title) == TitleKey(b.Title) && a.AppID == b.AppID
}

// TitleKey strips leading status glyphs (spinners, emoji) so animated titles compare equal.
func TitleKey(title string) string {
	return strings.TrimLeftFunc(title, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.Is(unicode.So, r) || unicode.Is(unicode.Sk, r)
	})
}
