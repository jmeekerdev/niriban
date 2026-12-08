package emit

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"github.com/jmeekerdev/niriban/internal/event"
)

// MaxPrompt is how much of a Claude prompt is kept.
const MaxPrompt = 500

// ShellArgs are the values a shell hook passes on the command line.
type ShellArgs struct {
	Kind     string // "start" or "end"
	Cmd      string
	Shell    string
	ShellPID int
	Status   int
}

// ShellEvent builds a shell start/end event.
func ShellEvent(env Env, a ShellArgs) (event.Wire, error) {
	if a.Kind != "start" && a.Kind != "end" {
		return event.Wire{}, fmt.Errorf("shell kind must be start or end, got %q", a.Kind)
	}
	d := env.fields("")
	d["host"] = env.Host
	d["user"] = env.User
	d["shell"] = a.Shell
	d["shell_pid"] = a.ShellPID
	d["ancestors"] = append([]int{a.ShellPID}, ancestorsOf(a.ShellPID)...)
	if a.Kind == "start" {
		d["cmd"] = a.Cmd
	} else {
		d["status"] = a.Status
	}
	return event.Wire{TSMs: now(), Source: "shell", Kind: a.Kind, Data: d}, nil
}

// IdleEvent builds an idle event (start/end/sleep/wake/lock/unlock).
func IdleEvent(kind string, sinceSec int) event.Wire {
	d := map[string]any{}
	if kind == "start" && sinceSec > 0 {
		d["since_sec"] = sinceSec
	}
	return event.Wire{TSMs: now(), Source: "idle", Kind: kind, Data: d}
}

type claudeHook struct {
	HookEventName string `json:"hook_event_name"`
	SessionID     string `json:"session_id"`
	Cwd           string `json:"cwd"`
	Prompt        string `json:"prompt"`
	Reason        string `json:"reason"`
	Source        string `json:"source"`
}

var claudeKinds = map[string]string{
	"SessionStart":     "session_start",
	"UserPromptSubmit": "prompt",
	"Stop":             "stop",
	"SessionEnd":       "session_end",
}

// ClaudeEvent builds an event from Claude Code hook JSON on r; ancestors start at the hook's parent.
func ClaudeEvent(env Env, r io.Reader, parentPID int) (event.Wire, error) {
	var h claudeHook
	if err := json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&h); err != nil {
		return event.Wire{}, fmt.Errorf("claude hook json: %w", err)
	}
	kind, ok := claudeKinds[h.HookEventName]
	if !ok {
		return event.Wire{}, fmt.Errorf("unsupported claude hook %q", h.HookEventName)
	}
	d := env.fields(h.Cwd)
	d["session_id"] = h.SessionID
	d["ancestors"] = append([]int{parentPID}, ancestorsOf(parentPID)...)
	if h.Prompt != "" {
		d["prompt"] = truncate(h.Prompt, MaxPrompt)
	}
	if reason := firstNonEmpty(h.Reason, h.Source); reason != "" {
		d["reason"] = reason
	}
	return event.Wire{TSMs: now(), Source: "claude", Kind: kind, Data: d}, nil
}

// SocketsFor lists the sockets to try: the user's own socket, then the shared one.
func SocketsFor(userSocket, sharedSocket string) []string {
	if v := os.Getenv("NIRIBAN_SOCKET"); v != "" {
		return []string{v}
	}
	return []string{userSocket, sharedSocket}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
