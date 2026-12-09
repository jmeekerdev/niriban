package shellhook

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// runHooked feeds input to an interactive shell with the hook loaded and a fake niriban that logs its args.
func runHooked(t *testing.T, shell string, argv []string, input string, pty bool, env ...string) []string {
	t.Helper()
	if _, err := exec.LookPath(shell); err != nil {
		t.Skipf("%s not installed", shell)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	fake := filepath.Join(dir, "fake")
	os.WriteFile(fake, []byte(fmt.Sprintf("#!/bin/sh\necho \"$*\" >> %q\n", log)), 0o755)
	hook := filepath.Join(dir, "hook")
	script, _ := Script(shell)
	os.WriteFile(hook, []byte(script), 0o644)

	var cmd *exec.Cmd
	if pty {
		if _, err := exec.LookPath("script"); err != nil {
			t.Skip("script(1) not installed")
		}
		cmd = exec.Command("script", "-qec", strings.Join(argv, " "), "/dev/null")
		r, w, _ := os.Pipe()
		cmd.Stdin = r
		go func() {
			time.Sleep(500 * time.Millisecond)
			fmt.Fprintf(w, "source %s\n%s", hook, input)
			time.Sleep(time.Second)
			w.Close()
		}()
	} else {
		cmd = exec.Command(argv[0], argv[1:]...)
		cmd.Stdin = strings.NewReader("source " + hook + "\n" + input)
	}
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "TERM=dumb", "HISTFILE=/dev/null",
		"HISTCONTROL=ignorespace", "XDG_CONFIG_HOME=" + dir, "XDG_DATA_HOME=" + dir, "NIRIBAN_BIN=" + fake}
	cmd.Env = append(cmd.Env, env...)
	cmd.Run()
	b, _ := os.ReadFile(log)
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

const session = "echo hi\n echo hidden\nfalse\nexit\n"

func assertSession(t *testing.T, shell string, lines []string) {
	t.Helper()
	want := []string{"start --shell " + shell, "--cmd echo hi", "end --shell " + shell, "--status 0",
		"--cmd false", "--status 1"}
	joined := strings.Join(lines, "\n")
	for _, w := range want {
		if !strings.Contains(joined, w) {
			t.Errorf("%s: missing %q in:\n%s", shell, w, joined)
		}
	}
	if strings.Contains(joined, "hidden") {
		t.Errorf("%s: space-prefixed command was recorded", shell)
	}
	if !strings.HasPrefix(lines[0], "emit shell start") || !strings.Contains(lines[1], "--status 0") {
		t.Errorf("%s: unexpected order:\n%s", shell, joined)
	}
}

func TestBashHook(t *testing.T) {
	assertSession(t, "bash", runHooked(t, "bash", []string{"bash", "--norc", "--noprofile", "-i"}, session, false))
}

// With ignoredups bash adds no history entry for a repeat; it must still count, and empty lines must not.
func TestBashHookCountsRepeatsAndHidesSpaced(t *testing.T) {
	out := filepath.Join(t.TempDir(), "history")
	input := "echo hi\necho hi\n\n echo hidden\n echo hidden\nfalse\nhistory > " + out + "\necho \"$HISTCONTROL\" >> " + out + "\nexit\n"
	lines := runHooked(t, "bash", []string{"bash", "--norc", "--noprofile", "-i"}, input, false, "HISTCONTROL=ignoreboth")
	joined := strings.Join(lines, "\n")
	if n := strings.Count(joined, "--cmd echo hi"); n != 2 {
		t.Errorf("repeat counted %d times, want 2:\n%s", n, joined)
	}
	if strings.Contains(joined, "hidden") {
		t.Errorf("space-prefixed command was recorded:\n%s", joined)
	}
	if s, e := strings.Count(joined, "shell start"), strings.Count(joined, "shell end"); s != e+1 { // exit has no end
		t.Errorf("%d starts, %d ends:\n%s", s, e, joined)
	}
	hist, _ := os.ReadFile(out)
	if strings.Contains(string(hist), "hidden") || !strings.HasSuffix(string(hist), "ignoredups\n") {
		t.Errorf("history/HISTCONTROL after session:\n%s", hist)
	}
}

// Without ignorespace the user keeps space-prefixed commands, so the hook records them too.
func TestBashHookRecordsSpacedWithoutIgnorespace(t *testing.T) {
	lines := runHooked(t, "bash", []string{"bash", "--norc", "--noprofile", "-i"}, " echo shown\nexit\n", false, "HISTCONTROL=")
	if !strings.Contains(strings.Join(lines, "\n"), "--cmd echo shown") {
		t.Errorf("space-prefixed command missing:\n%s", strings.Join(lines, "\n"))
	}
}

func TestZshHook(t *testing.T) {
	assertSession(t, "zsh", runHooked(t, "zsh", []string{"zsh", "-f", "-i"}, session, false))
}

func TestFishHook(t *testing.T) {
	lines := runHooked(t, "fish", []string{"fish", "--no-config", "-i"}, session, true)
	if len(lines) == 0 {
		t.Skip("fish produced no events (no usable pty?)")
	}
	assertSession(t, "fish", lines)
}

func TestClaudeSettingsIsValidJSON(t *testing.T) {
	var v map[string]any
	if err := json.Unmarshal([]byte(ClaudeSettings), &v); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownShell(t *testing.T) {
	if _, err := Script("csh"); err == nil {
		t.Fatal("csh accepted")
	}
}
