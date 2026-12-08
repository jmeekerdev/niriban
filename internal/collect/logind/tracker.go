package logind

// Tracker turns logind lock and sleep states into idle event kinds, dropping repeats.
type Tracker struct{ locked, asleep bool }

// Lock returns "lock" or "unlock" when the lock state changes, else "".
func (t *Tracker) Lock(locked bool) string {
	return flip(&t.locked, locked, "lock", "unlock")
}

// Sleep returns "sleep" or "wake" when the sleep state changes, else "".
func (t *Tracker) Sleep(asleep bool) string {
	return flip(&t.asleep, asleep, "sleep", "wake")
}

func flip(state *bool, v bool, on, off string) string {
	if *state == v {
		return ""
	}
	*state = v
	if v {
		return on
	}
	return off
}
