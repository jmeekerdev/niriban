package jira

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type call struct {
	method, path, body, auth string
}

// fake serves canned JSON per "METHOD path" and records the calls it got.
func fake(t *testing.T, replies map[string]string) (*Client, *[]call) {
	var calls []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, call{r.Method, r.URL.RequestURI(), string(b), r.Header.Get("Authorization")})
		reply, ok := replies[r.Method+" "+r.URL.Path]
		if !ok {
			w.WriteHeader(404)
			io.WriteString(w, `{"errorMessages":["Issue does not exist or you do not have permission to see it."],"errors":{}}`)
			return
		}
		io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return &Client{Base: srv.URL + "/", Email: "me@acme.test", Token: "tok", HTTP: srv.Client()}, &calls
}

const searchReply = `{"issues":[{"key":"OPS-12","fields":{"summary":"Rotate backups",
  "status":{"name":"In Progress","statusCategory":{"key":"indeterminate"}},"assignee":{"displayName":"Me"}}}]}`

func TestMineSearchesAssignedOpenIssues(t *testing.T) {
	c, calls := fake(t, map[string]string{"POST /rest/api/3/search/jql": searchReply})
	got, err := c.Mine()
	if err != nil {
		t.Fatal(err)
	}
	want := Issue{Key: "OPS-12", Summary: "Rotate backups", Status: "In Progress", Assignee: "Me", URL: c.Base + "browse/OPS-12"}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v", got)
	}
	var body struct{ JQL string }
	json.Unmarshal([]byte((*calls)[0].body), &body)
	if !strings.Contains(body.JQL, "assignee = currentUser()") || !strings.Contains(body.JQL, "statusCategory != Done") {
		t.Fatalf("jql %q", body.JQL)
	}
	if (*calls)[0].auth != "Basic bWVAYWNtZS50ZXN0OnRvaw==" {
		t.Fatalf("auth %q", (*calls)[0].auth)
	}
}

func TestSearchTextExcludesMineAndEscapes(t *testing.T) {
	c, calls := fake(t, map[string]string{"POST /rest/api/3/search/jql": searchReply})
	if _, err := c.Search(`say "hi"`); err != nil {
		t.Fatal(err)
	}
	var body struct{ JQL string }
	json.Unmarshal([]byte((*calls)[0].body), &body)
	if !strings.Contains(body.JQL, `text ~ "say \"hi\""`) || !strings.Contains(body.JQL, "assignee != currentUser() OR assignee is EMPTY") {
		t.Fatalf("jql %q", body.JQL)
	}
}

func TestSearchByKeyFetchesTheIssue(t *testing.T) {
	c, _ := fake(t, map[string]string{"GET /rest/api/3/issue/OPS-7": `{"key":"OPS-7","fields":{"summary":"Backups","status":{"name":"Done"}}}`})
	got, err := c.Search(" ops-7 ")
	if err != nil || len(got) != 1 || got[0].Key != "OPS-7" || got[0].Assignee != "" {
		t.Fatalf("got %+v %v", got, err)
	}
	if got, err := c.Search("OPS-8"); err != nil || len(got) != 0 {
		t.Fatalf("missing key: %+v %v", got, err)
	}
}

func TestCreateAssignsToMe(t *testing.T) {
	c, calls := fake(t, map[string]string{
		"GET /rest/api/3/myself": `{"accountId":"acc-1"}`,
		"POST /rest/api/3/issue": `{"id":"1","key":"OPS-13"}`,
	})
	got, err := c.Create("OPS", "Task", "Fix the thing")
	if err != nil || got.Key != "OPS-13" || got.Summary != "Fix the thing" || got.URL != c.Base+"browse/OPS-13" {
		t.Fatalf("got %+v %v", got, err)
	}
	var body struct {
		Fields struct {
			Project   struct{ Key string }
			IssueType struct{ Name string }
			Summary   string
			Assignee  struct{ AccountID string }
		}
	}
	json.Unmarshal([]byte((*calls)[1].body), &body)
	f := body.Fields
	if f.Project.Key != "OPS" || f.IssueType.Name != "Task" || f.Summary != "Fix the thing" || f.Assignee.AccountID != "acc-1" {
		t.Fatalf("body %s", (*calls)[1].body)
	}
}

func TestErrorsCarryJiraMessages(t *testing.T) {
	c, _ := fake(t, map[string]string{})
	_, err := c.Mine()
	if err == nil || !strings.Contains(err.Error(), "does not exist") || !strings.Contains(err.Error(), "404") {
		t.Fatalf("err %v", err)
	}
}
