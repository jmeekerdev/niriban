package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestWebPrintsLoginLinkAndOpensIt(t *testing.T) {
	var out bytes.Buffer
	var opened string
	d := webDeps{addr: "127.0.0.1:47321", token: func() (string, error) { return "tok", nil }, out: &out,
		open: func(url string) error { opened = url; return nil }}
	if err := webRun(d, nil); err != nil {
		t.Fatal(err)
	}
	want := "http://127.0.0.1:47321/login?t=tok"
	if strings.TrimSpace(out.String()) != want || opened != "" {
		t.Fatalf("printed %q, opened %q", out.String(), opened)
	}
	if err := webRun(d, []string{"-open"}); err != nil || opened != want {
		t.Fatalf("open: %v %q", err, opened)
	}
}

func TestWebReviewOpensTheEndOfDayReview(t *testing.T) {
	var opened string
	d := webDeps{addr: "127.0.0.1:47321", token: func() (string, error) { return "tok", nil },
		open: func(url string) error { opened = url; return nil }}
	if err := webRun(d, []string{"-open", "-review"}); err != nil || opened != "http://127.0.0.1:47321/login?t=tok#review" {
		t.Fatalf("%v %q", err, opened)
	}
}

func TestWebViewOpensAView(t *testing.T) {
	var opened string
	d := webDeps{addr: "127.0.0.1:47321", token: func() (string, error) { return "tok", nil },
		open: func(url string) error { opened = url; return nil }}
	if err := webRun(d, []string{"-open", "-view", "day"}); err != nil || opened != "http://127.0.0.1:47321/login?t=tok#day" {
		t.Fatalf("%v %q", err, opened)
	}
	if err := webRun(d, []string{"-view", "settings"}); err == nil {
		t.Fatal("unknown view accepted")
	}
}
