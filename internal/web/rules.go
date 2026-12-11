package web

import (
	"net/http"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/live"
)

// Rules is the rule editor's list: config.toml's rules run first and are read-only here.
type Rules struct {
	Fixed []config.Rule `json:"fixed"`
	Rules []config.Rule `json:"rules"`
	File  string        `json:"file"`
}

// Preview is how a draft of the editable rules would label recent windows.
type Preview struct {
	Windows []PreviewWindow `json:"windows"`
	Totals  []RuleTotal     `json:"totals"` // per draft rule, over every window, not just those listed
}

// PreviewWindow is one window or tab's focus time, labelled by the live rules and by the draft.
type PreviewWindow struct {
	attrib.Subject
	Sec    int64             `json:"sec"`
	Before Labelled          `json:"before"`
	After  Labelled          `json:"after"`
	Rule   *attrib.RuleMatch `json:"rule,omitempty"` // the draft rule that decides it
}

type Labelled struct {
	Label  string `json:"label"`
	Task   string `json:"task,omitempty"`
	Ignore bool   `json:"ignore,omitempty"`
}

type RuleTotal struct {
	Windows int   `json:"windows"`
	Sec     int64 `json:"sec"`
}

const (
	previewDays = 7
	previewMax  = 300 // windows listed besides those a draft rule decides or changes
)

func (s *Server) rules() Rules {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Rules{Fixed: nonNil(s.FixedRules), Rules: nonNil(s.UserRules), File: s.RulesFile}
}

// nonNil keeps an empty list a JSON [] rather than null.
func nonNil[T any](xs []T) []T {
	if xs == nil {
		return []T{}
	}
	return xs
}

func (s *Server) getRules(w http.ResponseWriter, r *http.Request) { reply(w, s.rules()) }

// saveRules checks the list, writes it, then swaps it into live attribution.
func (s *Server) saveRules(w http.ResponseWriter, r *http.Request) {
	var in struct{ Rules []config.Rule }
	if !decode(w, r, &in) {
		return
	}
	if _, err := s.Opt.WithRules(in.Rules); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	err := config.SaveRules(s.RulesFile, in.Rules)
	if err == nil {
		err = s.Opt.SetRules(in.Rules)
		s.UserRules = in.Rules
	}
	s.mu.Unlock()
	if err != nil {
		fail(w, err)
		return
	}
	if s.OnRules != nil {
		s.OnRules()
	}
	reply(w, s.rules())
}

// previewRules replays the last days under the live rules and under a draft, window by window.
func (s *Server) previewRules(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Rules []config.Rule
		Days  int
	}
	if !decode(w, r, &in) {
		return
	}
	draft, err := s.Opt.WithRules(in.Rules)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	days := previewDays
	if in.Days >= 1 && in.Days <= 31 {
		days = in.Days
	}
	to := s.Now()
	y, m, d := to.Date()
	from := time.Date(y, m, d-days+1, 0, 0, 0, 0, to.Location())
	evs, err := s.Store.Events(r.Context(), from.Add(-live.Lookback), to)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, compare(attrib.Sightings(evs, from, to, s.Opt), attrib.Sightings(evs, from, to, draft), draft, len(in.Rules)))
}

// compare joins the two labellings by window; the list keeps the longest windows plus any a draft rule touches.
func compare(before, after []attrib.Sighting, draft *attrib.Options, rules int) Preview {
	was := make(map[attrib.Subject]attrib.Sighting, len(before))
	for _, b := range before {
		was[b.Subject] = b
	}
	p := Preview{Windows: []PreviewWindow{}, Totals: make([]RuleTotal, rules)}
	for i, a := range after {
		b := was[a.Subject]
		pw := PreviewWindow{Subject: a.Subject, Sec: int64(a.Dur / time.Second),
			Before: Labelled{b.Label, b.Task, b.Ignore}, After: Labelled{a.Label, a.Task, a.Ignore}}
		if m, ok := draft.Match(a.Subject); ok {
			pw.Rule = &m
			if !m.Fixed {
				p.Totals[m.Index].Windows++
				p.Totals[m.Index].Sec += pw.Sec
			}
		}
		if i < previewMax || pw.Before != pw.After || pw.Rule != nil && !pw.Rule.Fixed {
			p.Windows = append(p.Windows, pw)
		}
	}
	return p
}
