// Command niriban is a local-first work tracker for the Niri compositor.
package main

import (
	"fmt"
	"os"
	"sort"
)

var version = "dev"

type command struct {
	summary string
	run     func(args []string) error
}

var commands = map[string]command{
	"daemon":     {"run the tracking service", runDaemon},
	"emit":       {"send an event from a hook (shell|idle|claude); silent, always exits 0", runEmit},
	"shell-init": {"print shell hook code (bash|zsh|fish) or Claude settings (claude)", runShellInit},
	"init":       {"write default config, token and systemd user unit", runInit},
	"doctor":     {"check that every component is installed and reporting", runDoctor},
	"events":     {"print recorded raw events", runEvents},
	"today":      {"show where today's time went, by context and task", runToday},
	"month":      {"show each day's totals for a month", runMonth},
	"timeline":   {"show today's attributed segments in order", runTimeline},
	"track":      {"start/stop your own timer, or add or correct past time", runTrack},
	"nudge":      {"answer a prompt (an absence, the end-of-day review)", runNudge},
	"jira":       {"list, search and create tickets; open a workspace for one", runJira},
	"tasks":      {"list open items from Jira and your task files; mark one done", runTasks},
	"worklog":    {"review the day's ticket time and log it to Jira", runWorklog},
	"reminders":  {"show or set the daily goal and reminders (JSON)", runReminders},
	"state":      {"stream live state as JSON lines (-once for one)", runState},
	"web":        {"print (or -open) the link that signs a browser in to the web UI", runWeb},
	"version":    {"print the version", func([]string) error { fmt.Println(version); return nil }},
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd, ok := commands[os.Args[1]]
	if !ok {
		fmt.Fprintf(os.Stderr, "niriban: unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err := cmd.run(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "niriban:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: niriban <command> [args]\n\ncommands:")
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(os.Stderr, "  %-11s %s\n", n, commands[n].summary)
	}
}
