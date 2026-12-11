// Package tasks gathers open work from task sources, such as Jira or a local task file, for the board.
package tasks

import (
	"strings"
)

// Item is one open piece of work a source offers.
type Item struct {
	Key      string `json:"key"`
	Summary  string `json:"summary"`
	Status   string `json:"status"`
	Assignee string `json:"assignee,omitempty"`
	URL      string `json:"url"`
	Source   string `json:"source"`
}

// Source is somewhere tasks come from; Finish marks one done there.
type Source interface {
	Name() string
	Mine() ([]Item, error) // may return stale items with an error
	Owns(key string) bool
	Browse(key string) string // "" when the task has no page
	Finishes() bool           // whether Done on the board should Finish here
	Finish(key string) (string, error)
}

// Status is how a source fared on its last listing.
type Status struct {
	Name   string `json:"name"`
	Finish bool   `json:"finish"`
	Error  string `json:"error,omitempty"`
}

// IsLocal reports whether key names an item from a local task file.
func IsLocal(key string) bool { return strings.HasPrefix(key, "#") }

// Sources is every configured source, in order.
type Sources []Source

// Mine merges every source's items, each stamped with its source and page.
func (ss Sources) Mine() ([]Item, []Status) {
	items, status := []Item{}, make([]Status, 0, len(ss))
	for _, s := range ss {
		got, err := s.Mine()
		st := Status{Name: s.Name(), Finish: s.Finishes()}
		if err != nil {
			st.Error = err.Error()
		}
		status = append(status, st)
		for _, i := range got {
			i.Source = s.Name()
			if i.URL == "" {
				i.URL = s.Browse(i.Key)
			}
			items = append(items, i)
		}
	}
	return items, status
}

// Find is the source that owns key, or nil.
func (ss Sources) Find(key string) Source {
	for _, s := range ss {
		if key != "" && s.Owns(key) {
			return s
		}
	}
	return nil
}

// SourceOf names the source that owns key, or "".
func (ss Sources) SourceOf(key string) string {
	if s := ss.Find(key); s != nil {
		return s.Name()
	}
	return ""
}

// Browse is key's page at its owner, or "".
func (ss Sources) Browse(key string) string {
	if s := ss.Find(key); s != nil {
		return s.Browse(key)
	}
	return ""
}

// Finish marks key done at its owner, if that source finishes; source is "" when nothing was asked.
func (ss Sources) Finish(key string) (source, status string, err error) {
	s := ss.Find(key)
	if s == nil || !s.Finishes() {
		return "", "", nil
	}
	status, err = s.Finish(key)
	return s.Name(), status, err
}

// Refresh drops cached listings so the next Mine asks again.
func (ss Sources) Refresh() {
	for _, s := range ss {
		if r, ok := s.(interface{ Refresh() }); ok {
			r.Refresh()
		}
	}
}
