package emit

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

func validate(t *testing.T, w event.Wire) event.Event {
	t.Helper()
	b, _ := json.Marshal(w)
	var back event.Wire
	json.Unmarshal(b, &back)
	e := event.FromWire(back, 1000, time.Now())
	if err := event.Validate(&e); err != nil {
		t.Fatalf("built event fails ingest schema: %v (%s)", err, b)
	}
	return e
}

func TestShellEventPassesSchema(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "myrepo")
	os.MkdirAll(filepath.Join(repo, ".git"), 0o755)
	os.MkdirAll(filepath.Join(repo, "sub"), 0o755)
	env := Env{Cwd: filepath.Join(repo, "sub"), Host: "h", User: "u", Task: "PROJ-1"}

	w, err := ShellEvent(env, ShellArgs{Kind: "start", Cmd: "ssh db-03", Shell: "bash", ShellPID: os.Getpid()})
	if err != nil {
		t.Fatal(err)
	}
	e := validate(t, w)
	if e.Data["repo"] != "myrepo" || e.Data["task"] != "PROJ-1" || e.Data["cmd"] != "ssh db-03" {
		t.Fatalf("data: %+v", e.Data)
	}
	anc := e.Data["ancestors"].([]any)
	if anc[0] != int64(os.Getpid()) || anc[1] != int64(os.Getppid()) {
		t.Fatalf("ancestors: %v", anc)
	}
	end, _ := ShellEvent(env, ShellArgs{Kind: "end", Status: 2, Shell: "zsh", ShellPID: os.Getpid()})
	if validate(t, end).Data["status"] != int64(2) {
		t.Fatal("status lost")
	}
	if _, err := ShellEvent(env, ShellArgs{Kind: "boom"}); err == nil {
		t.Fatal("bad kind accepted")
	}
}

func TestClaudeEventFromHookJSON(t *testing.T) {
	long := strings.Repeat("é", 400)
	in := `{"hook_event_name":"UserPromptSubmit","session_id":"s1","cwd":"/tmp","prompt":"` + long + `","transcript_path":"/x"}`
	w, err := ClaudeEvent(Env{Cwd: "/"}, strings.NewReader(in), os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	e := validate(t, w)
	p := e.Data["prompt"].(string)
	if e.Kind != "prompt" || e.Data["cwd"] != "/tmp" || len(p) > MaxPrompt || !strings.HasPrefix(long, p) {
		t.Fatalf("claude event: kind=%s len=%d data=%v", e.Kind, len(p), e.Data["cwd"])
	}
	if _, err := ClaudeEvent(Env{}, strings.NewReader(`{"hook_event_name":"PreToolUse"}`), 1); err == nil {
		t.Fatal("unsupported hook accepted")
	}
}

func TestIdleEventPassesSchema(t *testing.T) {
	if validate(t, IdleEvent("start", 120)).Data["since_sec"] != int64(120) {
		t.Fatal("since_sec lost")
	}
	validate(t, IdleEvent("unlock", 0))
}

func TestSendFallsBackToSecondSocket(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.sock")
	ln, err := net.Listen("unix", good)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan string, 1)
	go func() {
		c, _ := ln.Accept()
		line, _ := bufio.NewReader(c).ReadString('\n')
		got <- line
	}()
	if err := Send([]string{filepath.Join(dir, "missing.sock"), good}, IdleEvent("end", 0)); err != nil {
		t.Fatal(err)
	}
	if line := <-got; !strings.Contains(line, `"source":"idle"`) {
		t.Fatalf("line %q", line)
	}
	if err := Send([]string{filepath.Join(dir, "missing.sock")}, IdleEvent("end", 0)); err == nil {
		t.Fatal("expected error with no reachable socket")
	}
}
