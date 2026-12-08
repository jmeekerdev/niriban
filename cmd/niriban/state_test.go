package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCopyStateOnceStopsAfterFirstLine(t *testing.T) {
	var out bytes.Buffer
	if err := copyState(strings.NewReader("{\"a\":1}\n{\"a\":2}\n"), &out, true); err != nil {
		t.Fatal(err)
	}
	if out.String() != "{\"a\":1}\n" {
		t.Fatalf("got %q", out.String())
	}
}

func TestCopyStateFollowsUntilClosed(t *testing.T) {
	var out bytes.Buffer
	if err := copyState(strings.NewReader("1\n2\n"), &out, false); err != nil {
		t.Fatal(err)
	}
	if out.String() != "1\n2\n" {
		t.Fatalf("got %q", out.String())
	}
}
