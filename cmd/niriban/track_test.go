package main

import (
	"testing"
	"time"
)

var trackNow = time.Date(2026, 12, 8, 15, 30, 0, 0, time.Local)

func TestTrackStartAndStop(t *testing.T) {
	w, err := trackEvent([]string{"start", "-task", "OPS-1", "-meeting", "Weekly", "sync"}, trackNow)
	if err != nil || w.Source != "manual" || w.Kind != "start" || w.Data["label"] != "Weekly sync" ||
		w.Data["task"] != "OPS-1" || w.Data["meeting"] != true {
		t.Fatalf("start: %+v %v", w, err)
	}
	if w, err := trackEvent([]string{"stop"}, trackNow); err != nil || w.Kind != "stop" {
		t.Fatalf("stop: %+v %v", w, err)
	}
	if _, err := trackEvent([]string{"start"}, trackNow); err == nil {
		t.Fatal("start without label or task accepted")
	}
}

func TestTrackAddParsesTimes(t *testing.T) {
	w, err := trackEvent([]string{"add", "-from", "13:00", "-to", "2026-12-08T14:15:00", "Phone call"}, trackNow)
	if err != nil || w.Kind != "entry" {
		t.Fatalf("add: %+v %v", w, err)
	}
	from := time.Date(2026, 12, 8, 13, 0, 0, 0, time.Local)
	if w.Data["from_ms"] != from.UnixMilli() || w.Data["to_ms"] != from.Add(75*time.Minute).UnixMilli() {
		t.Fatalf("times: %+v", w.Data)
	}
	w, err = trackEvent([]string{"add", "-ignore", "-from", "2026-12-07 09:00", "-to", "now"}, trackNow)
	if err != nil || w.Data["ignore"] != true || w.Data["to_ms"] != trackNow.UnixMilli() {
		t.Fatalf("ignore: %+v %v", w, err)
	}
	// Segment edges from `timeline -json` keep their exact sub-second time.
	w, err = trackEvent([]string{"add", "-from", "2026-12-08T13:05:42.12-07:00", "-to", "2026-12-08T14:00:00-07:00", "X"}, trackNow)
	if err != nil || w.Data["from_ms"] != time.Date(2026, 12, 8, 20, 5, 42, 120e6, time.UTC).UnixMilli() {
		t.Fatalf("exact: %+v %v", w.Data, err)
	}
	for _, bad := range [][]string{
		{"add", "-from", "14:00", "-to", "13:00", "Backwards"},
		{"add", "-from", "14:00", "Open ended"},
		{"add", "-from", "13:00", "-to", "14:00"},
		{"add", "-from", "1pm", "-to", "14:00", "Bad time"},
		{"pause"},
	} {
		if _, err := trackEvent(bad, trackNow); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}
