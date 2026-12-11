package web

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/ticketws"
)

// Templates is the template editor's list; Default is jira.launch, used when no template claims a ticket.
type Templates struct {
	Templates []config.Template `json:"templates"`
	Default   [][]string        `json:"default"`
	Dir       string            `json:"dir"`
	Error     string            `json:"error,omitempty"` // files that could not be read
	Open      bool              `json:"open"`            // ticket workspaces can be opened from here
}

// TemplatePreview is a draft template filled in for one ticket key.
type TemplatePreview struct {
	Commands [][]string `json:"commands"`
	Picks    string     `json:"picks"` // the template that key would open with the draft saved; "" is jira.launch
	Error    string     `json:"error,omitempty"`
}

func (s *Server) templates() (Templates, []config.Template) {
	ts, err := config.LoadTemplates(s.TemplatesDir)
	out := Templates{Templates: nonNil(ts), Default: nonNil(s.JiraConfig.Launch),
		Dir: s.TemplatesDir, Open: s.Open != nil && s.JiraConfig.Enabled()}
	if err != nil {
		out.Error = err.Error()
	}
	return out, ts
}

func (s *Server) getTemplates(w http.ResponseWriter, r *http.Request) {
	out, _ := s.templates()
	reply(w, out)
}

type templateDraft struct {
	Was      string          `json:"was"` // the ID it was saved under, if it was
	Key      string          `json:"key"`
	Template config.Template `json:"template"`
}

// saveTemplate writes a template, renaming its file when its ID changed.
func (s *Server) saveTemplate(w http.ResponseWriter, r *http.Request) {
	var in templateDraft
	if !decode(w, r, &in) {
		return
	}
	t := in.Template
	if err := t.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ts := s.templates()
	if t.ID != in.Was && slices.ContainsFunc(ts, func(o config.Template) bool { return o.ID == t.ID }) {
		http.Error(w, "a template named "+t.ID+" already exists", http.StatusConflict)
		return
	}
	err := config.SaveTemplate(s.TemplatesDir, t)
	if err == nil && in.Was != "" && in.Was != t.ID {
		err = config.DeleteTemplate(s.TemplatesDir, in.Was)
	}
	if err != nil {
		fail(w, err)
		return
	}
	out, _ := s.templates()
	reply(w, out)
}

func (s *Server) deleteTemplate(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := config.DeleteTemplate(s.TemplatesDir, r.PathValue("id")); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	out, _ := s.templates()
	reply(w, out)
}

// previewTemplate fills a draft for a key and says which template that key would get once it is saved.
func (s *Server) previewTemplate(w http.ResponseWriter, r *http.Request) {
	var in templateDraft
	if !decode(w, r, &in) {
		return
	}
	key := strings.ToUpper(strings.TrimSpace(in.Key))
	url := "{url}"
	if u := s.Tasks.Browse(key); u != "" {
		url = u
	}
	_, ts := s.templates()
	ts = slices.DeleteFunc(ts, func(o config.Template) bool { return o.ID == in.Was || o.ID == in.Template.ID })
	ts = append(ts, in.Template)
	slices.SortFunc(ts, func(a, b config.Template) int { return strings.Compare(a.ID, b.ID) })
	out := TemplatePreview{Commands: nonNil(s.JiraConfig.Fill(in.Template.Launch, key, url))}
	if t := config.PickTemplate(ts, key); t != nil {
		out.Picks = t.ID
	}
	if err := in.Template.Validate(); err != nil {
		out.Error = err.Error()
	}
	reply(w, out)
}

// openTemplate opens a ticket's workspace with a saved template, to try it.
func (s *Server) openTemplate(w http.ResponseWriter, r *http.Request) {
	var in struct{ Key string }
	if !decode(w, r, &in) {
		return
	}
	key := strings.ToUpper(strings.TrimSpace(in.Key))
	if !ticketws.IsTicket(key) {
		http.Error(w, "not a ticket key", http.StatusBadRequest)
		return
	}
	if s.Open == nil {
		fail(w, errors.New("opening workspaces is not available"))
		return
	}
	s.Open(key, r.PathValue("id"))
	w.WriteHeader(http.StatusAccepted)
}
