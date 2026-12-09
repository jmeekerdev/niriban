// Package jira is a small Jira Cloud REST v3 client: list, search and create issues.
package jira

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Client talks to one Jira Cloud site with an account email and API token.
type Client struct {
	Base         string // site URL, e.g. https://acme.atlassian.net/
	Email, Token string
	HTTP         *http.Client
}

// Issue is the slice of a Jira issue the shell shows.
type Issue struct {
	Key      string `json:"key"`
	Summary  string `json:"summary"`
	Status   string `json:"status"`
	Assignee string `json:"assignee"`
	URL      string `json:"url"`
}

// New returns a client for base with a request timeout.
func New(base, email, token string) *Client {
	return &Client{Base: base, Email: email, Token: token, HTTP: &http.Client{Timeout: 20 * time.Second}}
}

const open = "statusCategory != Done ORDER BY updated DESC"

// Mine lists open issues assigned to the token's owner.
func (c *Client) Mine() ([]Issue, error) {
	return c.search("assignee = currentUser() AND " + open)
}

var keyQuery = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]+-[1-9][0-9]*$`)

// Search finds open issues not assigned to you by text; a bare key fetches that issue whoever has it.
func (c *Client) Search(q string) ([]Issue, error) {
	q = strings.TrimSpace(q)
	if keyQuery.MatchString(q) {
		return c.issue(strings.ToUpper(q))
	}
	return c.search(fmt.Sprintf("text ~ %s AND (assignee != currentUser() OR assignee is EMPTY) AND %s", quote(q), open))
}

// Create files an issue assigned to you and returns it.
func (c *Client) Create(project, issueType, summary string) (Issue, error) {
	var me struct{ AccountID string }
	if err := c.do("GET", "rest/api/3/myself", nil, &me); err != nil {
		return Issue{}, err
	}
	fields := map[string]any{
		"project": map[string]string{"key": project}, "issuetype": map[string]string{"name": issueType},
		"summary": summary, "assignee": map[string]string{"accountId": me.AccountID},
	}
	var made struct{ Key string }
	if err := c.do("POST", "rest/api/3/issue", map[string]any{"fields": fields}, &made); err != nil {
		return Issue{}, err
	}
	return Issue{Key: made.Key, Summary: summary, URL: c.Browse(made.Key)}, nil
}

// Browse is an issue's web URL.
func (c *Client) Browse(key string) string { return strings.TrimSuffix(c.Base, "/") + "/browse/" + key }

type rawIssue struct {
	Key    string
	Fields struct {
		Summary  string
		Status   struct{ Name string }
		Assignee *struct{ DisplayName string }
	}
}

func (c *Client) convert(r rawIssue) Issue {
	i := Issue{Key: r.Key, Summary: r.Fields.Summary, Status: r.Fields.Status.Name, URL: c.Browse(r.Key)}
	if r.Fields.Assignee != nil {
		i.Assignee = r.Fields.Assignee.DisplayName
	}
	return i
}

var fields = []string{"summary", "status", "assignee"}

func (c *Client) search(jql string) ([]Issue, error) {
	var res struct{ Issues []rawIssue }
	body := map[string]any{"jql": jql, "fields": fields, "maxResults": 50}
	if err := c.do("POST", "rest/api/3/search/jql", body, &res); err != nil {
		return nil, err
	}
	out := make([]Issue, 0, len(res.Issues))
	for _, r := range res.Issues {
		out = append(out, c.convert(r))
	}
	return out, nil
}

// issue fetches one issue; a missing or hidden one is an empty result, not an error.
func (c *Client) issue(key string) ([]Issue, error) {
	var r rawIssue
	err := c.do("GET", "rest/api/3/issue/"+url.PathEscape(key)+"?fields="+strings.Join(fields, ","), nil, &r)
	if s := (*statusError)(nil); errors.As(err, &s) && s.code == http.StatusNotFound {
		return []Issue{}, nil
	}
	if err != nil {
		return nil, err
	}
	return []Issue{c.convert(r)}, nil
}

type statusError struct {
	code int
	msg  string
}

func (e *statusError) Error() string { return fmt.Sprintf("jira: %d %s", e.code, e.msg) }

func (c *Client) do(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, strings.TrimSuffix(c.Base, "/")+"/"+path, body)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.Email, c.Token)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("jira: %w", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return fmt.Errorf("jira: %w", err)
	}
	if resp.StatusCode >= 300 {
		return &statusError{resp.StatusCode, errorText(b, resp.Status)}
	}
	return json.Unmarshal(b, out)
}

// errorText joins Jira's errorMessages and field errors, falling back to the HTTP status.
func errorText(b []byte, status string) string {
	var e struct {
		ErrorMessages []string
		Errors        map[string]string
	}
	json.Unmarshal(b, &e)
	msgs := e.ErrorMessages
	for f, m := range e.Errors {
		msgs = append(msgs, f+": "+m)
	}
	if len(msgs) == 0 {
		return status
	}
	slices.Sort(msgs[len(e.ErrorMessages):])
	return strings.Join(msgs, "; ")
}

// quote makes s a JQL string literal.
func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
