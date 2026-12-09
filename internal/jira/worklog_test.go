package jira

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var nine = time.Date(2026, 12, 8, 9, 30, 0, 0, time.FixedZone("CST", -6*3600))

const worklogsReply = `{"startAt":0,"total":2,"worklogs":[
 {"id":"100","author":{"accountId":"acc-1"},"started":"2026-12-08T09:30:00.000-0600","timeSpentSeconds":5400,
  "comment":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"Terminal: backups"}]},
   {"type":"paragraph","content":[{"type":"text","text":"Web: "},{"type":"text","text":"docs"}]}]},
  "properties":[{"key":"niriban","value":{"day":"2026-12-08"}}]},
 {"id":"101","author":{"accountId":"acc-2"},"started":"2026-12-08T13:00:00.000-0600","timeSpentSeconds":900}]}`

func TestWorklogsReadsDayAndCommentText(t *testing.T) {
	c, calls := fake(t, map[string]string{"GET /rest/api/3/issue/OPS-7/worklog": worklogsReply})
	got, err := c.Worklogs("OPS-7", nine.Add(-9*time.Hour), nine.Add(15*time.Hour))
	if err != nil || len(got) != 2 {
		t.Fatalf("got %+v %v", got, err)
	}
	want := Worklog{ID: "100", Author: "acc-1", Started: nine, D: 90 * time.Minute, Comment: "Terminal: backups\nWeb: docs", Day: "2026-12-08"}
	if g := got[0]; g.ID != want.ID || g.Author != want.Author || !g.Started.Equal(want.Started) || g.D != want.D || g.Comment != want.Comment || g.Day != want.Day {
		t.Errorf("got %+v", g)
	}
	if got[1].Day != "" || got[1].Comment != "" {
		t.Errorf("a worklog made by hand: %+v", got[1])
	}
	q := (*calls)[0].path
	if !strings.Contains(q, "expand=properties") || !strings.Contains(q, "startedAfter=1796711399999") || !strings.Contains(q, "startedBefore=1796797800000") {
		t.Errorf("query %s", q)
	}
}

func TestAddWorklogSendsADFAndTheDay(t *testing.T) {
	c, calls := fake(t, map[string]string{"POST /rest/api/3/issue/OPS-7/worklog": `{"id":"102"}`})
	id, err := c.AddWorklog("OPS-7", Worklog{Started: nine, D: 45 * time.Minute, Comment: "one\n\ntwo", Day: "2026-12-08"})
	if err != nil || id != "102" {
		t.Fatalf("id %q %v", id, err)
	}
	var body struct {
		Started          string
		TimeSpentSeconds int
		Comment          struct {
			Type    string
			Content []struct{ Content []struct{ Text string } }
		}
		Properties []struct {
			Key   string
			Value struct{ Day string }
		}
	}
	if err := json.Unmarshal([]byte((*calls)[0].body), &body); err != nil {
		t.Fatal(err)
	}
	if body.Started != "2026-12-08T09:30:00.000-0600" || body.TimeSpentSeconds != 2700 || body.Comment.Type != "doc" ||
		len(body.Comment.Content) != 2 || body.Comment.Content[1].Content[0].Text != "two" ||
		len(body.Properties) != 1 || body.Properties[0].Key != "niriban" || body.Properties[0].Value.Day != "2026-12-08" {
		t.Errorf("body %s", (*calls)[0].body)
	}
}

func TestUpdateAndDeleteWorklog(t *testing.T) {
	c, calls := fake(t, map[string]string{
		"PUT /rest/api/3/issue/OPS-7/worklog/100":    `{"id":"100"}`,
		"DELETE /rest/api/3/issue/OPS-7/worklog/100": ``,
	})
	if err := c.UpdateWorklog("OPS-7", Worklog{ID: "100", Started: nine, D: time.Hour, Day: "2026-12-08"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains((*calls)[0].body, "comment") {
		t.Errorf("an empty comment is left out: %s", (*calls)[0].body)
	}
	if err := c.DeleteWorklog("OPS-7", "100"); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 2 || (*calls)[1].method != "DELETE" {
		t.Errorf("calls %+v", *calls)
	}
}

func TestMeIsTheAccountID(t *testing.T) {
	c, _ := fake(t, map[string]string{"GET /rest/api/3/myself": `{"accountId":"acc-1"}`})
	if me, err := c.Me(); err != nil || me != "acc-1" {
		t.Fatalf("me %q %v", me, err)
	}
}
