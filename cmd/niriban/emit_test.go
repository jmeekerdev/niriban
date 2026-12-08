package main

import (
	"strings"
	"testing"
)

func TestBuildEventParsesHookArgs(t *testing.T) {
	w, err := buildEvent("shell", []string{"start", "--shell", "bash", "--pid", "1", "--cmd", "ssh -p 22 db"}, nil)
	if err != nil || w.Data["cmd"] != "ssh -p 22 db" || w.Kind != "start" {
		t.Fatalf("shell: %+v %v", w, err)
	}
	w, err = buildEvent("idle", []string{"start", "--since-sec", "120"}, nil)
	if err != nil || w.Data["since_sec"] != 120 {
		t.Fatalf("idle: %+v %v", w, err)
	}
	w, err = buildEvent("claude", nil, strings.NewReader(`{"hook_event_name":"Stop","session_id":"x"}`))
	if err != nil || w.Kind != "stop" {
		t.Fatalf("claude: %+v %v", w, err)
	}
	for _, bad := range [][]string{{"nope"}, {"shell"}, {"shell", "start", "--bogus"}} {
		if _, err := buildEvent(bad[0], bad[1:], nil); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}
