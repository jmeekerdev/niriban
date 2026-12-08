package logind

import "testing"

func TestTrackerReportsOnlyChanges(t *testing.T) {
	var tr Tracker
	steps := []struct {
		got, want string
	}{
		{tr.Lock(false), ""},
		{tr.Lock(true), "lock"},
		{tr.Lock(true), ""},
		{tr.Lock(false), "unlock"},
		{tr.Sleep(false), ""},
		{tr.Sleep(true), "sleep"},
		{tr.Sleep(true), ""},
		{tr.Sleep(false), "wake"},
	}
	for i, s := range steps {
		if s.got != s.want {
			t.Errorf("step %d: got %q, want %q", i, s.got, s.want)
		}
	}
}
