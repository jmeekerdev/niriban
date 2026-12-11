// Command webdev serves the web UI over a throwaway database with a fake Jira, for development.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/live"
	"github.com/jmeekerdev/niriban/internal/nudge"
	"github.com/jmeekerdev/niriban/internal/remind"
	"github.com/jmeekerdev/niriban/internal/store"
	"github.com/jmeekerdev/niriban/internal/tasks"
	"github.com/jmeekerdev/niriban/internal/web"
)

type fakeJira struct{}

func (fakeJira) Name() string         { return "Jira" }
func (fakeJira) Finishes() bool       { return true }
func (fakeJira) Owns(key string) bool { return !tasks.IsLocal(key) }

func (fakeJira) Mine() ([]tasks.Item, error) {
	return []tasks.Item{
		{Key: "OPS-101", Summary: "Rotate the staging TLS certificates", Status: "To Do"},
		{Key: "OPS-102", Summary: "Postgres failover drill write-up", Status: "In Progress"},
		{Key: "OPS-107", Summary: "Budget review for Q1 tooling", Status: "To Do"},
	}, nil
}
func (fakeJira) Browse(key string) string { return "https://example.atlassian.net/browse/" + key }

// Finish fails for OPS-107 so the board's error notice can be seen.
func (fakeJira) Finish(key string) (string, error) {
	if key == "OPS-107" {
		return "", fmt.Errorf("jira: %s has no transition to Done from here (can go to: In Review)", key)
	}
	return "Done", nil
}

// devTasks is the fake Jira and a sample Markdown task file in the data directory.
func devTasks(dir string) tasks.Sources {
	path := filepath.Join(dir, "todo.md")
	if _, err := os.Stat(path); err != nil {
		os.WriteFile(path, []byte("# Home\n- [ ] Clear the gutters\n- [ ] Book the boiler service\n\n# Hobby\n- [ ] Print the bracket v2\n"), 0o600)
	}
	return tasks.Sources{fakeJira{}, tasks.NewFile(path, true, time.Now)}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:47399", "listen address")
	dir := flag.String("dir", "", "data directory (default: a new temp dir)")
	nudges := flag.Bool("nudges", false, "seed an absence and a working day that has just ended, to show both prompts")
	alerts := flag.Bool("alerts", false, "a timed reminder due now and one a minute from now, to show reminders and notifications")
	planNudges := flag.Bool("plan-nudges", false, "ask about the task carried over four days (the deferral prompt)")
	flag.Parse()
	if *dir == "" {
		*dir, _ = os.MkdirTemp("", "niriban-webdev")
	}
	st, err := store.Open(filepath.Join(*dir, "niriban.db"))
	if err != nil {
		log.Fatal(err)
	}
	cfg := config.Default()
	cfg.Rules = []config.Rule{{AppID: `^org\.keepassxc`, Ignore: true}}
	if cfg.UserRules, err = config.LoadRules(filepath.Join(*dir, "rules.toml")); err != nil {
		log.Fatal(err)
	}
	opt, err := attrib.NewOptions(cfg)
	if err != nil {
		log.Fatal(err)
	}
	tr := live.NewTracker(opt, time.Minute)
	hub := live.NewHub()
	add := func(evs ...event.Event) {
		if err := st.Insert(context.Background(), evs...); err != nil {
			log.Fatal(err)
		}
		tr.Add(evs...)
	}
	seed(add)
	seedWeek(add, st)
	seedWindows(add)
	if *nudges {
		seedNudges(tr, add, st)
	} else if *planNudges {
		seedPlanNudges(tr, add, st)
	}
	rem, err := remind.Open(filepath.Join(*dir, "reminders.toml"), filepath.Join(*dir, "reminders.json"))
	if err != nil {
		log.Fatal(err)
	}
	if *alerts {
		seedAlerts(rem)
	}
	tr.Remind(rem)
	go live.Run(context.Background(), tr, hub, 5*time.Second)

	srv := &web.Server{Store: st, Hub: hub, Opt: opt, MinReport: time.Minute, Tasks: devTasks(*dir), Token: "dev", Addr: *addr,
		Now: time.Now, Log: slog.Default(), RulesFile: filepath.Join(*dir, "rules.toml"), OnRules: tr.Refresh, Reminders: rem,
		FixedRules: cfg.Rules, UserRules: cfg.UserRules,
		TemplatesDir: filepath.Join(*dir, "templates"), JiraConfig: devJira(),
		Open: func(key, tpl string) { log.Printf("would open workspace %s (template %q)", key, tpl) },
		Emit: func(w event.Wire) error { add(event.FromWire(w, os.Getuid(), time.Now())); return nil }}
	fmt.Printf("http://%s/login?t=dev  (data in %s)\n", *addr, *dir)
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
}

func seedAlerts(e *remind.Engine) {
	s := e.Settings()
	now := time.Now()
	s.Timed = []remind.Timed{{At: now.Format("15:04"), Text: "Stand-up in 5 minutes"},
		{At: now.Add(time.Minute).Format("15:04"), Text: "Fill in the timesheet", Action: "today"},
		{At: now.Add(3 * time.Hour).Format("15:04"), Text: "Wrap up"}}
	if err := e.Save(s); err != nil {
		log.Fatal(err)
	}
}

// devJira mirrors the default launch list, with an AI user so every entry shows.
func devJira() config.Jira {
	j := config.Default().Jira
	j.AIUser = "claude"
	return j
}

// seed writes manual entries over the morning so the day view has something to show.
func seed(add func(...event.Event)) {
	now := time.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	entry := func(h, m, mins int, label, task string, meeting bool) event.Event {
		from := day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
		return event.Event{TS: from, Source: "manual", Kind: "entry", UID: os.Getuid(), Data: map[string]any{
			"from_ms": from.UnixMilli(), "to_ms": from.Add(time.Duration(mins) * time.Minute).UnixMilli(),
			"label": label, "task": task, "meeting": meeting}}
	}
	add(
		entry(8, 30, 25, "Slack: #infra-ops", "", false),
		entry(8, 55, 1, "Email (Outlook)", "", false),
		entry(8, 56, 1, "Slack: #general", "", false),
		entry(8, 57, 1, "Email (Outlook)", "", false),
		entry(9, 0, 30, "Weekly ops sync", "", true),
		entry(9, 30, 55, "Jira OPS-102", "OPS-102", false),
		entry(10, 40, 40, "SSH: db-03", "OPS-102", false),
		entry(11, 30, 20, "Write notes", "", false),
	)
}

// seedWeek fills the past nine days and plans one task on four of them, so it shows as carried over.
func seedWeek(add func(...event.Event), st *store.Store) {
	ctx, now := context.Background(), time.Now()
	mid := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	entry := func(from time.Time, mins int, label, task string, meeting bool) event.Event {
		return event.Event{TS: from, Source: "manual", Kind: "entry", UID: os.Getuid(), Data: map[string]any{
			"from_ms": from.UnixMilli(), "to_ms": from.Add(time.Duration(mins) * time.Minute).UnixMilli(),
			"label": label, "task": task, "meeting": meeting}}
	}
	stuck, err := st.AddTask(ctx, "", "Migrate backup jobs", now)
	if err != nil {
		log.Fatal(err)
	}
	for n := 1; n <= 9; n++ {
		day := mid.AddDate(0, 0, -n)
		if wd := day.Weekday(); wd == time.Saturday || wd == time.Sunday {
			continue
		}
		at := day.Add(9 * time.Hour)
		add(entry(at, 30, "Standup", "", true),
			entry(at.Add(30*time.Minute), 60+10*n, "Jira OPS-102", "OPS-102", false),
			entry(at.Add(3*time.Hour), 15+5*(n%3), "Drop-in / 1:1", "", false),
			entry(at.Add(4*time.Hour), 90-5*n, "Terminal: infra", "OPS-7", false))
		if n <= 4 {
			if err := st.SetPlan(ctx, day.Format(time.DateOnly), []int64{stuck.ID}); err != nil {
				log.Fatal(err)
			}
		}
	}
}

// seedWindows records yesterday's late afternoon window by window (after seedWeek's entries), for the rule editor.
func seedWindows(add func(...event.Event)) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day()-1, 15, 30, 0, 0, now.Location())
	ev := func(min int, source, kind string, data map[string]any) event.Event {
		return event.Event{TS: start.Add(time.Duration(min) * time.Minute), Source: source, Kind: kind, UID: os.Getuid(), Data: data}
	}
	focus := func(min int, app, title string) event.Event {
		return ev(min, "wm", "focus", map[string]any{"app_id": app, "title": title, "pid": 100})
	}
	tab := func(min, id int, url, title string) []event.Event {
		return []event.Event{ev(min, "browser", "tab", map[string]any{"window_id": 1, "tab_id": id, "url": url, "title": title}),
			focus(min, "brave-browser", title+" - Brave")}
	}
	for m := 0; m <= 150; m++ {
		add(ev(m, "daemon", "heartbeat", map[string]any{}))
	}
	add(focus(0, "foot", "~/src/infra"))
	add(ev(19, "browser", "focus", map[string]any{"window_id": 1}))
	add(tab(20, 7, "https://github.com/acme/infra/pull/42", "Fix backup rotation by dev · Pull Request #42 · acme/infra")...)
	add(tab(45, 8, "https://wiki.corp/ops/runbooks/backups", "Backups runbook - Ops wiki")...)
	add(tab(65, 9, "https://wiki.corp/eng/onboarding", "Onboarding - Eng wiki")...)
	add(focus(80, "org.keepassxc.KeePassXC", "Passwords.kdbx - KeePassXC"))
	add(focus(83, "org.gnome.Nautilus", "Downloads"))
	add(tab(95, 10, "https://bank.example/accounts", "Accounts - Example Bank")...)
	add(focus(105, "foot", "~/src/infra"))
}

// seedNudges: away from 40 to 5 minutes ago, back on a timer, and the working day ended 35 minutes ago.
func seedNudges(tr *live.Tracker, add func(...event.Event), st *store.Store) {
	now := time.Now()
	mid := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tr.Nudge(nudge.Config{AwayMin: 5 * time.Minute, AwayMax: time.Hour, LockMin: time.Minute, Fresh: 30 * time.Minute,
		DayEnd: now.Add(-35 * time.Minute).Sub(mid)}, live.Sources{Plan: func(day string) []nudge.PlanTask {
		n, _ := st.OpenPlanned(context.Background(), day)
		return make([]nudge.PlanTask, n) // only the count of open tasks matters after the day ends
	}})
	ev := func(ago time.Duration, source, kind string, data map[string]any) event.Event {
		return event.Event{TS: now.Add(-ago), Source: source, Kind: kind, UID: os.Getuid(), Data: data}
	}
	add(ev(40*time.Minute, "idle", "start", map[string]any{}), ev(5*time.Minute, "idle", "end", map[string]any{}),
		ev(5*time.Minute, "manual", "start", map[string]any{"label": "Write notes", "task": "", "meeting": false}))
}

// seedPlanNudges keeps the working day open on a timer, so plan prompts such as the deferral one appear.
func seedPlanNudges(tr *live.Tracker, add func(...event.Event), st *store.Store) {
	ctx := context.Background()
	tr.Nudge(nudge.Config{Fresh: 30 * time.Minute, DayEnd: 24*time.Hour - time.Minute, Gap: 45 * time.Minute},
		live.Sources{Plan: func(day string) []nudge.PlanTask {
			st.CarryOver(ctx, day)
			items, _ := st.Plan(ctx, day)
			var out []nudge.PlanTask
			for _, it := range items {
				t, _ := st.Task(ctx, it.TaskID)
				out = append(out, nudge.PlanTask{ID: t.ID, Key: t.Key, Title: t.Title, Deferrals: it.Deferrals, Done: !t.Done.IsZero()})
			}
			return out
		}})
	add(event.Event{TS: time.Now(), Source: "manual", Kind: "start", UID: os.Getuid(), Data: map[string]any{"label": "Write notes"}})
}
