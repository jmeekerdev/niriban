package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jmeekerdev/niriban/internal/tasks"
)

func taskFile(t *testing.T) (tasks.Sources, string) {
	p := filepath.Join(t.TempDir(), "todo.md")
	os.WriteFile(p, []byte("# Home\n- [ ] Fix the gutter\n- [ ] Prune roses\n"), 0o600)
	return tasks.Sources{tasks.NewFile(p, false, nil)}, p
}

func TestTasksListsEverySourcesItems(t *testing.T) {
	ss, _ := taskFile(t)
	var out bytes.Buffer
	if err := tasksRun(ss, &out, nil); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "#fix-the-gutter") || !strings.Contains(got, "Prune roses") || !strings.Contains(got, "todo.md") {
		t.Fatalf("out %q", got)
	}
	out.Reset()
	tasksRun(ss, &out, []string{"-json"})
	var items []tasks.Item
	if err := json.Unmarshal(out.Bytes(), &items); err != nil || len(items) != 2 || items[1].Status != "Home" {
		t.Fatalf("%v %+v", err, items)
	}
}

func TestTasksDoneFinishesEvenWhenTheBoardWouldNot(t *testing.T) {
	ss, p := taskFile(t)
	var out bytes.Buffer
	if err := tasksRun(ss, &out, []string{"done", "#prune-roses"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); !strings.Contains(string(b), "- [x] Prune roses") {
		t.Fatalf("file %q", b)
	}
	if err := tasksRun(ss, &out, []string{"done", "#nothing"}); err == nil || !strings.Contains(err.Error(), "no source") {
		t.Fatalf("err %v", err)
	}
}

func TestTasksWithNoSourcesSaysHowToAddOne(t *testing.T) {
	var out bytes.Buffer
	if err := tasksRun(nil, &out, nil); err != nil || !strings.Contains(out.String(), "[tasks] files") {
		t.Fatalf("%v %q", err, out.String())
	}
}
