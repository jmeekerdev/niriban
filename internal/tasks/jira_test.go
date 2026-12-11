package tasks

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jmeekerdev/niriban/internal/jira"
)

func TestJiraListsMyIssuesAsItems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"issues":[{"key":"OPS-12","fields":{"summary":"Rotate backups","status":{"name":"To Do"},"assignee":{"displayName":"Me"}}}]}`)
	}))
	defer srv.Close()
	j := Jira{Site: srv.URL, Connect: func() (*jira.Client, error) { return jira.New(srv.URL, "e", "t"), nil }, FinishOnDone: true}
	items, err := j.Mine()
	if err != nil || len(items) != 1 || items[0] != (Item{Key: "OPS-12", Summary: "Rotate backups", Status: "To Do", Assignee: "Me", URL: srv.URL + "/browse/OPS-12"}) {
		t.Fatalf("%+v %v", items, err)
	}
	if j.Name() != "Jira" || !j.Finishes() || !j.Owns("OPS-12") || j.Owns("#ops-12") || j.Owns("ops-12") {
		t.Fatal("identity")
	}
}

func TestJiraReportsATokenProblem(t *testing.T) {
	j := Jira{Site: "https://x.test", Connect: func() (*jira.Client, error) { return nil, errors.New("no token") }}
	if _, err := j.Mine(); err == nil {
		t.Fatal("no error")
	}
	if j.Browse("OPS-1") != "https://x.test/browse/OPS-1" {
		t.Fatal(j.Browse("OPS-1"))
	}
}
