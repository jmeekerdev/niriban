package jira

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Worklog is time logged on an issue.
type Worklog struct {
	ID      string
	Author  string // account id
	Started time.Time
	D       time.Duration
	Comment string // plain text; lines become paragraphs
	Day     string // the day niriban logged it for (YYYY-MM-DD); empty when made elsewhere
}

const (
	startedLayout = "2006-01-02T15:04:05.000-0700"
	dayProperty   = "niriban"
)

// Me is the token owner's account id.
func (c *Client) Me() (string, error) {
	var me struct{ AccountID string }
	err := c.do("GET", "rest/api/3/myself", nil, &me)
	return me.AccountID, err
}

// Worklogs lists an issue's worklogs started in [from, to), with niriban's day property; Jira's "after" is exclusive.
func (c *Client) Worklogs(key string, from, to time.Time) ([]Worklog, error) {
	q := url.Values{"expand": {"properties"}, "maxResults": {"5000"},
		"startedAfter": {fmt.Sprint(from.UnixMilli() - 1)}, "startedBefore": {fmt.Sprint(to.UnixMilli())}}
	var res struct {
		Worklogs []struct {
			ID               string
			Author           struct{ AccountID string }
			Started          string
			TimeSpentSeconds int
			Comment          *adf
			Properties       []struct {
				Key   string
				Value struct{ Day string }
			}
		}
	}
	if err := c.do("GET", worklogPath(key, "")+"?"+q.Encode(), nil, &res); err != nil {
		return nil, err
	}
	out := make([]Worklog, 0, len(res.Worklogs))
	for _, r := range res.Worklogs {
		started, err := time.Parse(startedLayout, r.Started)
		if err != nil {
			return nil, fmt.Errorf("jira: worklog %s: %w", r.ID, err)
		}
		w := Worklog{ID: r.ID, Author: r.Author.AccountID, Started: started, D: time.Duration(r.TimeSpentSeconds) * time.Second}
		if r.Comment != nil {
			w.Comment = r.Comment.text()
		}
		for _, p := range r.Properties {
			if p.Key == dayProperty {
				w.Day = p.Value.Day
			}
		}
		out = append(out, w)
	}
	return out, nil
}

// AddWorklog logs w on the issue and returns the new worklog's id.
func (c *Client) AddWorklog(key string, w Worklog) (string, error) {
	var made struct{ ID string }
	err := c.do("POST", worklogPath(key, ""), worklogBody(w), &made)
	return made.ID, err
}

// UpdateWorklog replaces the time, start and comment of worklog w.ID.
func (c *Client) UpdateWorklog(key string, w Worklog) error {
	return c.do("PUT", worklogPath(key, w.ID), worklogBody(w), nil)
}

// DeleteWorklog removes a worklog.
func (c *Client) DeleteWorklog(key, id string) error {
	return c.do("DELETE", worklogPath(key, id), nil, nil)
}

func worklogPath(key, id string) string {
	p := "rest/api/3/issue/" + url.PathEscape(key) + "/worklog"
	if id != "" {
		p += "/" + url.PathEscape(id)
	}
	return p
}

func worklogBody(w Worklog) map[string]any {
	body := map[string]any{
		"started":          w.Started.Format(startedLayout),
		"timeSpentSeconds": int(w.D / time.Second),
		"properties":       []any{map[string]any{"key": dayProperty, "value": map[string]string{"day": w.Day}}},
	}
	if doc := paragraphs(w.Comment); doc != nil {
		body["comment"] = doc
	}
	return body
}

// adf is an Atlassian Document Format node.
type adf struct {
	Type    string `json:"type"`
	Version int    `json:"version,omitempty"`
	Text    string `json:"text,omitempty"`
	Content []adf  `json:"content,omitempty"`
}

// paragraphs makes a document with one paragraph per non-blank line; nil when there are none.
func paragraphs(s string) *adf {
	doc := adf{Type: "doc", Version: 1}
	for _, line := range strings.Split(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			doc.Content = append(doc.Content, adf{Type: "paragraph", Content: []adf{{Type: "text", Text: line}}})
		}
	}
	if doc.Content == nil {
		return nil
	}
	return &doc
}

// text flattens a document: each block's text on its own line.
func (n adf) text() string {
	if n.Type == "text" {
		return n.Text
	}
	var parts []string
	inline := true
	for _, ch := range n.Content {
		parts = append(parts, ch.text())
		inline = inline && ch.Type == "text"
	}
	if inline {
		return strings.Join(parts, "")
	}
	return strings.Join(parts, "\n")
}
