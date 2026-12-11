package main

import (
	"strings"
	"testing"
)

func TestNudgeAnswer(t *testing.T) {
	ws, err := nudgeEvents([]string{"answer", "-note", "Sam", "away:1000-61000", "people"})
	if err != nil || len(ws) != 2 || ws[0].Data["label"] != "Drop-in / 1:1: Sam" || ws[1].Kind != "dismiss" {
		t.Fatalf("%+v %v", ws, err)
	}
}

func TestNudgeAnswerWithMinutes(t *testing.T) {
	ws, err := nudgeEvents([]string{"answer", "-note", "Design review", "-min", "1", "away:0-600000", "meeting"})
	if err != nil || ws[0].Data["to_ms"] != int64(60000) || ws[0].Data["label"] != "Meeting: Design review" {
		t.Fatalf("%+v %v", ws, err)
	}
}

func TestNudgeUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"answer"}, {"answer", "eod:2026-12-10"}, {"shout", "a", "b"}} {
		if _, err := nudgeEvents(args); err == nil || !strings.Contains(err.Error(), "usage") {
			t.Errorf("%v: %v", args, err)
		}
	}
}
