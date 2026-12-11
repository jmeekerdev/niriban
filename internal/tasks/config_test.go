package tasks

import (
	"testing"

	"github.com/jmeekerdev/niriban/internal/config"
)

func TestFromConfigIsJiraThenEachFile(t *testing.T) {
	cfg := config.Default()
	if len(FromConfig(cfg)) != 0 {
		t.Fatal("sources by default")
	}
	cfg.Jira.URL, cfg.Jira.Email, cfg.Jira.TokenFile = "https://acme.atlassian.net", "me@acme.test", "/t"
	cfg.Tasks.Files = []string{"/a/todo.md", "/b/todo.txt"}
	cfg.Tasks.FinishOnDone = false
	ss := FromConfig(cfg)
	if len(ss) != 3 || ss[0].Name() != "Jira" || !ss[0].Finishes() || ss[1].Name() != "todo.md" || ss[2].Name() != "todo.txt" || ss[1].Finishes() {
		t.Fatalf("%v", ss)
	}
}
