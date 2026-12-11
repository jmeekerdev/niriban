package wm

import (
	"os/exec"
	"testing"
)

func TestShellQuoteSurvivesTheShell(t *testing.T) {
	argv := []string{"printf", "%s|", "it's", "a b", `$HOME "x"`, ";"}
	out, err := exec.Command("sh", "-c", ShellQuote(argv)).Output()
	if err != nil {
		t.Fatal(err)
	}
	if want := `it's|a b|$HOME "x"|;|`; string(out) != want {
		t.Fatalf("got %q want %q", out, want)
	}
}

func TestFreeNumberSkipsUsedNames(t *testing.T) {
	if got := FreeNumber([]Workspace{{Name: "1"}, {Name: "OPS-1"}, {Name: "3"}}); got != "2" {
		t.Fatalf("got %s", got)
	}
}

func TestShellEscapeSurvivesTheShell(t *testing.T) {
	argv := []string{"printf", "%s|", "it's", "a b", `$HOME "x"`, ";", "", "naïve\\n"}
	out, err := exec.Command("sh", "-c", ShellEscape(argv)).Output()
	if err != nil {
		t.Fatal(err)
	}
	if want := `it's|a b|$HOME "x"|;||naïve\n|`; string(out) != want {
		t.Fatalf("got %q want %q", out, want)
	}
}
