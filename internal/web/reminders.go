package web

import (
	"net/http"

	"github.com/jmeekerdev/niriban/internal/remind"
)

func (s *Server) getReminders(w http.ResponseWriter, r *http.Request) {
	if s.Reminders == nil {
		http.Error(w, "reminders are off", http.StatusNotFound)
		return
	}
	reply(w, struct {
		remind.Settings
		Saved bool `json:"saved"` // false until first saved: the defaults are showing
	}{s.Reminders.Settings(), s.Reminders.Saved()})
}

// saveReminders checks and writes the settings, then republishes the state so every front-end sees them.
func (s *Server) saveReminders(w http.ResponseWriter, r *http.Request) {
	if s.Reminders == nil {
		http.Error(w, "reminders are off", http.StatusNotFound)
		return
	}
	var in remind.Settings
	if !decode(w, r, &in) {
		return
	}
	if err := s.Reminders.Save(in); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if s.OnRules != nil {
		s.OnRules()
	}
	w.WriteHeader(http.StatusNoContent)
}
