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
	"github.com/jmeekerdev/niriban/internal/jira"
	"github.com/jmeekerdev/niriban/internal/live"
	"github.com/jmeekerdev/niriban/internal/nudge"
	"github.com/jmeekerdev/niriban/internal/store"
	"github.com/jmeekerdev/niriban/internal/web"
)

type fakeJira struct{}

func (fakeJira) Mine() ([]jira.Issue, error) {
	return []jira.Issue{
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

func main() {
	addr := flag.String("addr", "127.0.0.1:47399", "listen address")
	dir := flag.String("dir", "", "data directory (default: a new temp dir)")
	nudges := flag.Bool("nudges", false, "seed an absence and a working day that has just ended, to show both prompts")
	planNudges := flag.Bool("plan-nudges", false, "ask about the task carried over four days (the deferral prompt)")
	flag.Parse()
	if *dir == "" {
		*dir, _ = os.MkdirTemp("", "niriban-webdev")
	}
	st, err := store.Open(filepath.Join(*dir, "niriban.db"))
	if err != nil {
		log.Fatal(err)
	}
	opt, err := attrib.NewOptions(config.Default())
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
	if *nudges {
		seedNudges(tr, add, st)
	} else if *planNudges {
		seedPlanNudges(tr, add, st)
	}
	go live.Run(context.Background(), tr, hub, 5*time.Second)

	srv := &web.Server{Store: st, Hub: hub, Opt: opt, MinReport: time.Minute, Jira: fakeJira{}, FinishTickets: true, Token: "dev", Addr: *addr,
		Now: time.Now, Log: slog.Default(),
		Open: func(key string) { log.Printf("would open workspace %s", key) },
		Emit: func(w event.Wire) error { add(event.FromWire(w, os.Getuid(), time.Now())); return nil }}
	fmt.Printf("http://%s/login?t=dev  (data in %s)\n", *addr, *dir)
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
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

// seedNudges: away from 40 to 5 minutes ago, back on a timer, and the working day ended 35 minutes ago.
func seedNudges(tr *live.Tracker, add func(...event.Event), st *store.Store) {
	now := time.Now()
	mid := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tr.Nudge(nudge.Config{AwayMin: 5 * time.Minute, AwayMax: time.Hour, Fresh: 30 * time.Minute,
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
