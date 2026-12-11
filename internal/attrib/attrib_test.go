package attrib

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
)

var day = time.Date(2026, 12, 8, 0, 0, 0, 0, time.Local)

func at(hms string) time.Time {
	t, err := time.ParseInLocation("15:04:05", hms, time.Local)
	if err != nil {
		panic(err)
	}
	return day.Add(time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second)
}

type kv = map[string]any

func ev(hms, source, kind string, data kv) event.Event {
	return event.Event{TS: at(hms), Source: source, Kind: kind, Data: data}
}

// day builds an event log with a heartbeat every minute from..to, so nothing is dead time unless removed.
func log(from, to string, evs ...event.Event) []event.Event {
	for t := at(from); t.Before(at(to)); t = t.Add(time.Minute) {
		evs = append(evs, event.Event{TS: t, Source: "daemon", Kind: "heartbeat", Data: kv{}})
	}
	slices.SortStableFunc(evs, func(a, b event.Event) int { return a.TS.Compare(b.TS) })
	return evs
}

func terminal(hms string) event.Event {
	return ev(hms, "niri", "focus", kv{"app_id": "foot", "title": "zsh", "pid": 100})
}

func brave(hms, title string) event.Event {
	return ev(hms, "niri", "focus", kv{"app_id": "brave-browser", "title": title + " - Brave", "pid": 200})
}

func tabEv(hms, kind string, tab int, url, title string, audible bool) event.Event {
	return ev(hms, "browser", kind, kv{"window_id": 1, "tab_id": tab, "url": url, "title": title, "audible": audible})
}

func shellEv(hms, kind, cmd string) event.Event {
	d := kv{"shell_pid": 300, "cwd": "/home/u/src/niriban", "repo": "niriban", "ancestors": []any{300.0, 100.0}}
	if cmd != "" {
		d["cmd"] = cmd
	}
	return ev(hms, "shell", kind, d)
}

func opts(t *testing.T, mod func(*config.Config)) *Options {
	cfg := config.Default()
	if mod != nil {
		mod(&cfg)
	}
	o, err := NewOptions(cfg)
	if err != nil {
		t.Fatal(err)
	}
	o.Owner = 0 // test events default to UID 0
	o.UserName = func(uid int) string { return map[int]string{1001: "ai"}[uid] }
	return o
}

// render prints segments as "HH:MM:SS-HH:MM:SS label [task]" lines for compact comparison.
func render(segs []Segment) string {
	var b strings.Builder
	for _, s := range segs {
		fmt.Fprintf(&b, "%s-%s %s", s.Start.Format("15:04:05"), s.End.Format("15:04:05"), s.Label)
		if s.Task != "" {
			fmt.Fprintf(&b, " [%s]", s.Task)
		}
		if s.Confidence == Low {
			b.WriteString(" ?")
		}
		b.WriteString("\n")
	}
	return b.String()
}

func check(t *testing.T, got []Segment, want ...string) {
	t.Helper()
	if g, w := render(got), strings.Join(want, "\n")+"\n"; g != w {
		t.Errorf("segments:\n%s\nwant:\n%s", g, w)
	}
}

func TestFocusTerminalThenBrowserTab(t *testing.T) {
	evs := log("09:00:00", "09:20:00",
		shellEv("08:59:00", "end", ""),
		terminal("09:00:00"),
		shellEv("09:02:00", "start", "ssh -p 22 admin@db-03"),
		shellEv("09:05:00", "end", ""),
		ev("09:09:58", "browser", "focus", kv{"window_id": 1}),
		tabEv("09:09:59", "tab", 7, "https://app.slack.com/client/T/C", "infra-ops (Channel) - Acme - Slack", false),
		brave("09:10:00", "infra-ops (Channel) - Acme - Slack"),
		tabEv("09:15:00", "tab", 8, "https://acme.atlassian.net/browse/OPS-7", "[OPS-7] Backups - Jira", false),
		brave("09:15:01", "[OPS-7] Backups - Jira"),
	)
	got := Build(evs, at("09:00:00"), at("09:20:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:02:00 Terminal: niriban",
		"09:02:00-09:05:00 SSH: db-03",
		"09:05:00-09:10:00 Terminal: niriban",
		"09:10:00-09:15:00 Slack: #infra-ops",
		"09:15:00-09:20:00 Jira OPS-7 [OPS-7]",
	)
}

func TestIdleIsBackdatedAndDeadGapsCountAsOff(t *testing.T) {
	evs := log("09:00:00", "09:25:00",
		terminal("09:00:00"),
		ev("09:12:00", "idle", "start", kv{"since_sec": 120}),
		ev("09:15:00", "idle", "end", kv{}),
	)
	evs = slices.DeleteFunc(evs, func(e event.Event) bool { // daemon down 09:16-09:21
		return e.TS.After(at("09:16:30")) && e.TS.Before(at("09:20:30"))
	})
	got := Build(evs, at("09:00:00"), at("09:25:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:10:00 Terminal ?",
		"09:15:00-09:16:00 Terminal ?",
		"09:21:00-09:25:00 Terminal ?",
	)
}

// A daemon restart forgets idle, lock and sleep left open by the previous run (e.g. a reboot while locked).
func TestDaemonStartClosesOpenAwayState(t *testing.T) {
	evs := log("09:00:00", "09:10:00",
		terminal("09:00:00"),
		ev("09:01:00", "idle", "start", kv{"since_sec": 0}),
		ev("09:01:00", "idle", "lock", kv{}),
		ev("09:01:00", "idle", "sleep", kv{}),
	)
	evs = slices.DeleteFunc(evs, func(e event.Event) bool { // powered off 09:02-09:05
		return e.TS.After(at("09:01:30")) && e.TS.Before(at("09:05:00"))
	})
	evs = append(evs, ev("09:05:00", "daemon", "start", kv{}))
	slices.SortStableFunc(evs, func(a, b event.Event) int { return a.TS.Compare(b.TS) })
	got := Build(evs, at("09:00:00"), at("09:10:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:01:00 Terminal ?",
		"09:05:00-09:10:00 Terminal ?",
	)
}

func TestMeetingCaptureOutranksIdleButNotSleep(t *testing.T) {
	teams := "https://teams.cloud.microsoft/v2/"
	evs := log("10:00:00", "10:40:00",
		terminal("10:00:00"),
		tabEv("10:00:00", "tab", 5, teams, "(3) Calendar | Meeting join | Weekly ops sync | Microsoft Teams", false),
		ev("10:00:01", "browser", "media", kv{"window_id": 1, "tab_id": 5, "capturing": true}),
		tabEv("10:02:00", "tab", 5, teams, "Weekly ops sync | Microsoft Teams", true),
		ev("10:10:00", "idle", "start", kv{"since_sec": 120}),
		ev("10:20:00", "browser", "snapshot", kv{"focused_window_id": -1}),
		ev("10:20:00", "browser", "media", kv{"window_id": 1, "tab_id": 5, "capturing": true}),
		ev("10:25:00", "idle", "sleep", kv{}),
		ev("10:26:00", "idle", "wake", kv{}),
		ev("10:30:00", "browser", "media", kv{"window_id": 1, "tab_id": 5, "capturing": false}),
		tabEv("10:30:00", "audible", 5, teams, "Weekly ops sync | Microsoft Teams", false),
	)
	got := Build(evs, at("10:00:00"), at("10:40:00"), opts(t, nil))
	check(t, got,
		"10:00:00-10:02:00 Terminal ?",
		"10:02:00-10:25:00 Meeting: Weekly ops sync",
		"10:26:00-10:30:00 Meeting: Weekly ops sync",
	)
}

func TestAudibleOnlyMeetingNeedsMinimumLength(t *testing.T) {
	teams := "https://teams.microsoft.com/"
	evs := log("11:00:00", "11:20:00",
		terminal("11:00:00"),
		tabEv("11:01:00", "audible", 9, teams, "Chat | Microsoft Teams", true),
		tabEv("11:01:02", "audible", 9, teams, "Chat | Microsoft Teams", false),
		tabEv("11:05:00", "audible", 9, teams, "Standup | Microsoft Teams", true),
		tabEv("11:06:00", "audible", 9, teams, "Standup | Microsoft Teams", false),
		tabEv("11:07:00", "audible", 9, teams, "Standup | Microsoft Teams", true),
		tabEv("11:09:00", "audible", 9, teams, "Standup | Microsoft Teams", false),
	)
	got := Build(evs, at("11:00:00"), at("11:20:00"), opts(t, nil))
	check(t, got,
		"11:00:00-11:05:00 Terminal ?",
		"11:05:00-11:09:00 Meeting: Standup ?",
		"11:09:00-11:20:00 Terminal ?",
	)
}

// PipeWire shows the browser recording: an open meeting-site tab is a captured meeting, no sound needed.
func TestBrowserRecordingWithMeetingTabIsCapturedMeeting(t *testing.T) {
	teams := "https://teams.cloud.microsoft/"
	mic := func(hms string, on bool) event.Event {
		return ev(hms, "pipewire", "capture", kv{"app": "brave", "capturing": on})
	}
	evs := log("10:00:00", "10:20:00",
		terminal("10:00:00"),
		mic("10:02:00", true), // no meeting tab yet: e.g. a voice search
		mic("10:03:00", false),
		tabEv("10:04:00", "tab", 9, teams, "Standup | Microsoft Teams", false),
		mic("10:05:00", true),
		ev("10:06:00", "idle", "start", kv{"since_sec": 0}),
		mic("10:15:00", false),
		ev("10:15:00", "idle", "end", kv{}),
	)
	check(t, Build(evs, at("10:00:00"), at("10:20:00"), opts(t, nil)),
		"10:00:00-10:05:00 Terminal ?",
		"10:05:00-10:15:00 Meeting: Standup",
		"10:15:00-10:20:00 Terminal ?",
	)
}

// Brave was killed: its old Teams tab was never closed. Only the newest meeting tab is in the call.
func TestRecordingCreditsNewestMeetingTabOnly(t *testing.T) {
	teams := "https://teams.cloud.microsoft/"
	evs := log("10:00:00", "10:20:00",
		terminal("10:00:00"),
		tabEv("10:00:00", "tab", 9, teams, "Standup | Microsoft Teams", false),
		ev("10:05:00", "browser", "snapshot", kv{"focused_window_id": 1}), // Brave restarted
		tabEv("10:06:00", "tab", 20, teams, "Retro | Microsoft Teams", false),
		tabEv("10:07:00", "tab", 21, "https://example.com/", "Docs", false),
		ev("10:08:00", "pipewire", "capture", kv{"app": "brave", "capturing": true}),
		ev("10:18:00", "pipewire", "capture", kv{"app": "brave", "capturing": false}),
	)
	want := []string{
		"10:00:00-10:08:00 Terminal ?",
		"10:08:00-10:18:00 Meeting: Retro",
		"10:18:00-10:20:00 Terminal ?",
	}
	for range 20 { // tabs live in a map: the answer must not depend on its order
		check(t, Build(evs, at("10:00:00"), at("10:20:00"), opts(t, nil)), want...)
	}
}

// Slack sits open all day: a huddle is the meeting tab that plays sound while the browser records.
func TestSlackHuddleIsTheAudibleMeetingTab(t *testing.T) {
	teams, slack := "https://teams.cloud.microsoft/", "https://app.slack.com/client/T1/C2"
	evs := log("10:00:00", "10:20:00",
		terminal("10:00:00"),
		tabEv("10:00:00", "tab", 9, teams, "Standup | Microsoft Teams", false),
		tabEv("10:01:00", "tab", 4, slack, "general (Channel) - Acme - Slack", false),
		ev("10:05:00", "pipewire", "capture", kv{"app": "brave", "capturing": true}),
		tabEv("10:05:00", "audible", 4, slack, "general (Channel) - Acme - Slack", true),
		tabEv("10:06:00", "audible", 9, teams, "(1) Standup | Microsoft Teams", false), // Teams chat ticks over
		ev("10:15:00", "pipewire", "capture", kv{"app": "brave", "capturing": false}),
		tabEv("10:15:00", "audible", 4, slack, "general (Channel) - Acme - Slack", false),
	)
	check(t, Build(evs, at("10:00:00"), at("10:20:00"), opts(t, nil)),
		"10:00:00-10:05:00 Terminal ?",
		"10:05:00-10:15:00 Meeting: Slack huddle",
		"10:15:00-10:20:00 Terminal ?",
	)
}

// Replayed from a real huddle: Slack runs it in an about:blank popup titled "<channel> - <workspace> - Slack".
func TestSlackHuddlePopupNamesTheHuddle(t *testing.T) {
	slack := "https://app.slack.com/client/T1/C2"
	mic := func(hms string, on bool) event.Event {
		return ev(hms, "pipewire", "capture", kv{"app": "brave", "capturing": on})
	}
	popup := func(hms, title string) event.Event {
		return ev(hms, "browser", "tab", kv{"window_id": 2, "tab_id": 8, "url": "about:", "title": title, "audible": false})
	}
	evs := log("21:50:00", "22:00:00",
		terminal("21:50:00"),
		tabEv("21:55:25", "tab", 4, slack, "ops-alerts (Channel) - Acme - 8 new items - Slack", false),
		popup("21:55:38", "about:blank"),
		popup("21:55:39", "- Acme - Slack"),
		mic("21:55:39", true),
		popup("21:55:42", "ops-alerts - Acme - Slack"),
		tabEv("21:55:42", "audible", 4, slack, "ops-alerts (Channel) - Acme - 8 new items - Slack [Main] 🏠🎤", true),
		mic("21:55:42", false), // PipeWire flickers while the huddle settles
		mic("21:55:43", true),
		popup("21:57:07", "about:blank"),
		mic("21:57:07", false),
		tabEv("21:57:10", "audible", 4, slack, "ops-alerts (Channel) - Acme - 8 new items - Slack [Main] 🏠", false),
	)
	check(t, Build(evs, at("21:50:00"), at("22:00:00"), opts(t, nil)),
		"21:50:00-21:55:39 Terminal ?",
		"21:55:39-21:57:07 Meeting: Slack huddle: ops-alerts",
		"21:57:07-22:00:00 Terminal ?",
	)
}

// A Teams call keeps its name while the idle Slack tab keeps reporting new unread counts.
func TestTeamsCallIsNotStolenByBusySlackTab(t *testing.T) {
	teams, slack := "https://teams.cloud.microsoft/", "https://app.slack.com/client/T1/C2"
	slackTab := func(hms, title string) event.Event {
		return tabEv(hms, "tab", 4, slack, title+" - Acme - Slack", false)
	}
	evs := log("10:00:00", "10:20:00",
		terminal("10:00:00"),
		tabEv("10:00:00", "tab", 9, teams, "Retro | Microsoft Teams", false),
		ev("10:05:00", "pipewire", "capture", kv{"app": "brave", "capturing": true}),
		tabEv("10:05:00", "audible", 9, teams, "Retro | Microsoft Teams", true),
		slackTab("10:07:00", "(1) general (Channel)"),
		slackTab("10:09:00", "(2) general (Channel)"),
		ev("10:15:00", "pipewire", "capture", kv{"app": "brave", "capturing": false}),
		tabEv("10:15:00", "audible", 9, teams, "Retro | Microsoft Teams", false),
	)
	check(t, Build(evs, at("10:00:00"), at("10:20:00"), opts(t, nil)),
		"10:00:00-10:05:00 Terminal ?",
		"10:05:00-10:15:00 Meeting: Retro",
		"10:15:00-10:20:00 Terminal ?",
	)
}

func TestDaemonStartForgetsRecording(t *testing.T) {
	teams := "https://teams.cloud.microsoft/"
	evs := log("10:00:00", "10:10:00",
		terminal("10:00:00"),
		tabEv("10:00:00", "tab", 9, teams, "Standup | Microsoft Teams", false),
		ev("10:01:00", "pipewire", "capture", kv{"app": "brave", "capturing": true}),
		ev("10:04:00", "daemon", "start", kv{}), // crashed while recording; the new run sees nothing
	)
	check(t, Build(evs, at("10:00:00"), at("10:10:00"), opts(t, nil)),
		"10:00:00-10:01:00 Terminal ?",
		"10:01:00-10:04:00 Meeting: Standup",
		"10:04:00-10:10:00 Terminal ?",
	)
}

// Live view: a pause in an audio-only meeting keeps it current until the pause outlasts audibleHold.
func TestAudibleMeetingHoldsThroughPauseAtEnd(t *testing.T) {
	teams := "https://teams.microsoft.com/"
	evs := log("11:00:00", "11:12:00",
		terminal("11:00:00"),
		tabEv("11:05:00", "audible", 9, teams, "Standup | Microsoft Teams", true),
		ev("11:05:00", "idle", "start", kv{"since_sec": 0}),
		tabEv("11:08:00", "audible", 9, teams, "Standup | Microsoft Teams", false),
	)
	sofar := slices.DeleteFunc(slices.Clone(evs), func(e event.Event) bool { return e.TS.After(at("11:09:30")) })
	check(t, Build(sofar, at("11:00:00"), at("11:09:30"), opts(t, nil)),
		"11:00:00-11:05:00 Terminal ?",
		"11:05:00-11:09:30 Meeting: Standup ?",
	)
	check(t, Build(evs, at("11:00:00"), at("11:12:00"), opts(t, nil)),
		"11:00:00-11:05:00 Terminal ?",
		"11:05:00-11:08:00 Meeting: Standup ?",
	)
}

func TestClaudeSessionRulesAndClipping(t *testing.T) {
	claude := func(hms, kind string) event.Event {
		return ev(hms, "claude", kind, kv{"session_id": "s1", "cwd": "/home/claude/work/infra", "repo": "infra",
			"ancestors": []any{400.0, 300.0, 100.0}})
	}
	evs := log("12:00:00", "12:30:00",
		shellEv("11:50:00", "start", "sudo -iu claude"),
		terminal("11:55:00"),
		claude("12:05:00", "session_start"),
		claude("12:06:00", "prompt"),
		claude("12:10:00", "session_end"),
		ev("12:15:00", "niri", "focus", kv{"app_id": "org.keepassxc.KeePassXC", "title": "vault", "pid": 500}),
		ev("12:20:00", "niri", "focus", kv{"app_id": "org.gnome.Nautilus", "title": "Files", "pid": 600}),
	)
	got := Build(evs, at("12:00:00"), at("12:25:00"), opts(t, func(c *config.Config) {
		c.Rules = []config.Rule{{AppID: `keepassxc`, Ignore: true}, {AppID: `Nautilus`, Label: "Files", Task: "OPS-9"}}
	}))
	check(t, got,
		"12:00:00-12:05:00 Terminal: niriban",
		"12:05:00-12:10:00 Claude Code: infra",
		"12:10:00-12:15:00 Terminal: niriban",
		"12:20:00-12:25:00 Files [OPS-9]",
	)
}

func TestBrowserTitleLagKeepsTheWindowsTab(t *testing.T) {
	teams := "https://teams.cloud.microsoft/v2/"
	evs := log("13:00:00", "13:05:00",
		ev("12:59:59", "browser", "focus", kv{"window_id": 1}),
		tabEv("13:00:00", "tab", 5, teams, "Chat | Microsoft Teams", false),
		brave("13:00:00", "Chat | Microsoft Teams"),
		ev("13:01:00", "browser", "focus", kv{"window_id": -1}), // a Brave popup took focus
		tabEv("13:02:00", "tab", 5, "https://app.slack.com/client/T/C", "ops (Channel) - Acme - Slack", false),
		brave("13:02:01", "ops (Channel) - Acme - Slack"),
	)
	got := Build(evs, at("13:00:00"), at("13:05:00"), opts(t, nil))
	check(t, got,
		"13:00:00-13:02:00 Teams",
		"13:02:00-13:05:00 Slack: #ops",
	)
}

func TestMeetingChimesAreNotAMeeting(t *testing.T) {
	teams := "https://teams.microsoft.com/"
	title := "(13) Calendar | Meeting with Jane | Microsoft Teams"
	evs := log("14:00:00", "14:10:00",
		terminal("14:00:00"),
		tabEv("14:01:00", "audible", 9, teams, title, true),
		tabEv("14:01:03", "audible", 9, teams, title, false),
		tabEv("14:03:00", "audible", 9, teams, title, true),
		tabEv("14:03:03", "audible", 9, teams, title, false),
	)
	check(t, Build(evs, at("14:00:00"), at("14:10:00"), opts(t, nil)), "14:00:00-14:10:00 Terminal ?")
}

func TestOtherUsersAreMarked(t *testing.T) {
	asAI := func(e event.Event) event.Event { e.UID = 1001; return e }
	aiShell := func(hms, kind, cmd string, ancestors []any) event.Event {
		e := asAI(ev(hms, "shell", kind, kv{"shell_pid": 700, "cwd": "/home/ai", "cmd": cmd, "ancestors": ancestors}))
		return e
	}
	evs := log("15:00:00", "15:20:00",
		asAI(ev("15:00:00", "niri", "focus", kv{"app_id": "kitty", "title": "kitty", "pid": 600})),
		aiShell("15:02:00", "start", "claude", []any{700.0, 600.0}),
		// my own terminal, with a shell switched to the AI user inside it
		ev("15:10:00", "niri", "focus", kv{"app_id": "kitty", "title": "kitty", "pid": 100}),
		aiShell("15:12:00", "end", "", []any{700.0, 650.0, 100.0}),
		ev("15:15:00", "niri", "focus", kv{"app_id": "kitty", "title": "kitty", "pid": 800}),
	)
	got := Build(evs, at("15:00:00"), at("15:20:00"), opts(t, nil))
	check(t, got,
		"15:00:00-15:02:00 Terminal (ai) ?",
		"15:02:00-15:10:00 Claude Code: ~ (ai)",
		"15:10:00-15:12:00 Terminal ?",
		"15:12:00-15:15:00 Terminal: ~ (ai)",
		"15:15:00-15:20:00 Terminal ?",
	)
	if got[1].User != "ai" || got[2].User != "" {
		t.Errorf("User fields: %q %q", got[1].User, got[2].User)
	}
}

func manualEntry(logged, from, to string, data kv) event.Event {
	data["from_ms"] = at(from).UnixMilli()
	data["to_ms"] = at(to).UnixMilli()
	return ev(logged, "manual", "entry", data)
}

// A manual timer is what the user says they did: it beats focus, idle, lock and even dead time.
func TestManualTimerBeatsEverything(t *testing.T) {
	evs := log("09:00:00", "09:30:00",
		terminal("09:00:00"),
		ev("09:05:00", "manual", "start", kv{"label": "Standup", "meeting": true}),
		ev("09:08:00", "idle", "start", kv{"since_sec": 0}),
		ev("09:08:00", "idle", "lock", kv{}),
		ev("09:12:00", "idle", "unlock", kv{}),
		ev("09:12:00", "idle", "end", kv{}),
		ev("09:15:00", "manual", "start", kv{"label": "Planning", "task": "OPS-9"}),
		ev("09:20:00", "manual", "stop", kv{}),
	)
	evs = slices.DeleteFunc(evs, func(e event.Event) bool { // daemon down 09:16-09:19
		return e.TS.After(at("09:15:30")) && e.TS.Before(at("09:19:30"))
	})
	got := Build(evs, at("09:00:00"), at("09:30:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:05:00 Terminal ?",
		"09:05:00-09:15:00 Meeting: Standup",
		"09:15:00-09:20:00 Planning [OPS-9]",
		"09:20:00-09:30:00 Terminal ?",
	)
	if !got[1].Meeting || !got[1].Manual || got[0].Manual {
		t.Errorf("flags: %+v", got)
	}
}

func TestManualTimerRunsThroughRestartToNow(t *testing.T) {
	evs := log("09:00:00", "09:10:00",
		terminal("09:00:00"),
		ev("09:02:00", "manual", "start", kv{"label": "Design review"}),
		ev("09:05:00", "daemon", "start", kv{}),
	)
	got := Build(evs, at("09:00:00"), at("09:10:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:02:00 Terminal ?",
		"09:02:00-09:10:00 Design review",
	)
}

// Entries rewrite past time; a later entry wins where they overlap, and ignore removes time.
func TestManualEntriesRewriteThePast(t *testing.T) {
	evs := log("09:00:00", "09:20:00",
		terminal("09:00:00"),
		manualEntry("09:10:00", "09:02:00", "09:06:00", kv{"label": "Review", "task": "OPS-9"}),
		manualEntry("09:11:00", "09:04:00", "09:05:00", kv{"ignore": true}),
		manualEntry("09:12:00", "09:05:30", "09:08:00", kv{"label": "Call", "meeting": true}),
	)
	got := Build(evs, at("09:00:00"), at("09:20:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:02:00 Terminal ?",
		"09:02:00-09:04:00 Review [OPS-9]",
		"09:05:00-09:05:30 Review [OPS-9]",
		"09:05:30-09:08:00 Meeting: Call",
		"09:08:00-09:20:00 Terminal ?",
	)
}

// Reports of a past day also load entries logged later; those must not stretch the day.
func TestManualEntryLoggedAfterTheDay(t *testing.T) {
	evs := log("09:00:00", "09:10:00", terminal("09:00:00"))
	evs = append(evs, manualEntry("23:00:00", "09:03:00", "09:04:00", kv{"label": "Phone"}))
	got := Build(evs, at("09:00:00"), at("09:10:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:03:00 Terminal ?",
		"09:03:00-09:04:00 Phone",
		"09:04:00-09:10:00 Terminal ?",
	)
}

// Every window on a workspace named after a ticket counts toward it, even one showing another key.
func TestTicketWorkspaceCreditsItsTicket(t *testing.T) {
	onWs := func(hms string, e event.Event) event.Event {
		e.Data["workspace_name"] = "OPS-12"
		return e
	}
	evs := log("09:00:00", "09:15:00",
		onWs("09:00:00", terminal("09:00:00")),
		tabEv("09:05:00", "tab", 8, "https://acme.atlassian.net/browse/OPS-7", "[OPS-7] Backups - Jira", false),
		onWs("09:05:01", brave("09:05:01", "[OPS-7] Backups - Jira")),
		terminal("09:10:00"),
	)
	got := Build(evs, at("09:00:00"), at("09:15:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:05:01 Terminal [OPS-12] ?",
		"09:05:01-09:10:00 Jira OPS-7 [OPS-12]",
		"09:10:00-09:15:00 Terminal ?",
	)
}

// An empty workspace named after a ticket still credits the ticket; other empty workspaces credit nothing.
func TestEmptyTicketWorkspaceCreditsItsTicket(t *testing.T) {
	evs := log("09:00:00", "09:15:00",
		terminal("09:00:00"),
		ev("09:05:00", "niri", "unfocus", kv{"workspace_name": "OPS-12"}),
		ev("09:10:00", "niri", "unfocus", kv{"workspace_name": "scratch"}),
	)
	got := Build(evs, at("09:00:00"), at("09:15:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:05:00 Terminal ?",
		"09:05:00-09:10:00 Workspace OPS-12 [OPS-12]",
	)
}

// Window events are recorded as "wm" now; older days in the store still hold "niri" ones.
func TestWindowEventsFromAnyCompositor(t *testing.T) {
	evs := log("09:00:00", "09:15:00",
		ev("09:00:00", "wm", "focus", kv{"app_id": "foot", "title": "zsh", "pid": 100}),
		ev("09:05:00", "wm", "unfocus", kv{"workspace_name": "OPS-12"}),
		terminal("09:10:00"),
	)
	got := Build(evs, at("09:00:00"), at("09:15:00"), opts(t, nil))
	check(t, got,
		"09:00:00-09:05:00 Terminal ?",
		"09:05:00-09:10:00 Workspace OPS-12 [OPS-12]",
		"09:10:00-09:15:00 Terminal ?",
	)
}
