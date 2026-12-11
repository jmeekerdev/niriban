package tasks

import (
	"regexp"

	"github.com/jmeekerdev/niriban/internal/jira"
)

// Jira offers the open issues assigned to you on one Jira Cloud site.
type Jira struct {
	Site         string
	Connect      func() (*jira.Client, error) // called per request, so a fixed token file needs no restart
	FinishOnDone bool
}

var jiraKey = regexp.MustCompile(`^[A-Z][A-Z0-9_]+-[1-9][0-9]*$`)

func (j Jira) Name() string             { return "Jira" }
func (j Jira) Finishes() bool           { return j.FinishOnDone }
func (j Jira) Owns(key string) bool     { return jiraKey.MatchString(key) }
func (j Jira) Browse(key string) string { return jira.New(j.Site, "", "").Browse(key) }

func (j Jira) Mine() ([]Item, error) {
	c, err := j.Connect()
	if err != nil {
		return nil, err
	}
	issues, err := c.Mine()
	out := make([]Item, 0, len(issues))
	for _, i := range issues {
		out = append(out, Item{Key: i.Key, Summary: i.Summary, Status: i.Status, Assignee: i.Assignee, URL: i.URL})
	}
	return out, err
}

func (j Jira) Finish(key string) (string, error) {
	c, err := j.Connect()
	if err != nil {
		return "", err
	}
	return c.Finish(key)
}
