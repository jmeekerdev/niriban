package jira

import (
	"fmt"
	"net/url"
	"strings"
)

type transition struct {
	ID   string
	Name string
	To   struct {
		Name           string
		StatusCategory struct{ Key string }
	}
}

// Finish moves an issue to a Done-category status, preferring one named Done, and returns that status.
func (c *Client) Finish(key string) (string, error) {
	path := "rest/api/3/issue/" + url.PathEscape(key) + "/transitions"
	var res struct{ Transitions []transition }
	if err := c.do("GET", path, nil, &res); err != nil {
		return "", err
	}
	t, ok := pickDone(res.Transitions)
	if !ok {
		return "", fmt.Errorf("jira: %s has no transition to Done from here (can go to: %s)", key, targets(res.Transitions))
	}
	return t.To.Name, c.do("POST", path, map[string]any{"transition": map[string]string{"id": t.ID}}, nil)
}

func pickDone(ts []transition) (transition, bool) {
	var first *transition
	for i, t := range ts {
		if t.To.StatusCategory.Key != "done" {
			continue
		}
		if strings.EqualFold(t.To.Name, "Done") {
			return t, true
		}
		if first == nil {
			first = &ts[i]
		}
	}
	if first == nil {
		return transition{}, false
	}
	return *first, true
}

func targets(ts []transition) string {
	names := make([]string, 0, len(ts))
	for _, t := range ts {
		names = append(names, t.To.Name)
	}
	if len(names) == 0 {
		return "nothing"
	}
	return strings.Join(names, ", ")
}
