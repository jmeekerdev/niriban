package daemon

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/live"
	"github.com/jmeekerdev/niriban/internal/nudge"
	"github.com/jmeekerdev/niriban/internal/store"
)

const (
	stalledWindow = 30 // days back a ticket counts as having been worked on
	answersWindow = 60 // days of earlier answers prompts consult
)

// nudgeConfig turns the [nudges] settings into package nudge's terms.
func (d *Daemon) nudgeConfig() nudge.Config {
	n := d.Config.Nudges
	return nudge.Config{AwayMin: n.AwayMin.Duration, AwayMax: n.AwayMax.Duration, LockMin: n.LockMin.Duration, Fresh: nudgeFresh,
		DayStart: n.DayStart.Duration, DayEnd: n.DayEnd.Duration, Gap: n.Gap.Duration,
		QuietStart: n.QuietStart.Duration, QuietEnd: n.QuietEnd.Duration, Midday: n.Midday.Duration,
		Long: n.CheckLong.Duration, Untasked: n.CheckUntasked.Duration, StalledDays: n.StalledDays}
}

// nudgeSources reads the plan on each ask; stalled tickets and earlier answers once a day.
func (d *Daemon) nudgeSources(st *store.Store) live.Sources {
	ctx := context.Background()
	warn := func(what string, err error) {
		if err != nil {
			d.Log.Warn("prompts could not read "+what, "err", err)
		}
	}
	carry := daily(func(day string) error { return st.CarryOver(ctx, day) }) // a write: once a day is enough
	return live.Sources{
		Plan: func(day string) []nudge.PlanTask {
			warn("yesterday's plan", carry(day))
			ps, err := planTasks(ctx, st, day)
			warn("the plan", err)
			return ps
		},
		Stalled: daily(func(day string) []nudge.Stale {
			s, err := stalledTickets(ctx, st, day)
			warn("stalled tickets", err)
			return s
		}),
		Before: daily(func(day string) map[string]bool {
			b, err := answeredBefore(ctx, st, day)
			warn("earlier answers", err)
			return b
		}),
	}
}

// daily remembers f's answer for the latest day asked.
func daily[T any](f func(day string) T) func(day string) T {
	var (
		mu   sync.Mutex
		last string
		v    T
	)
	return func(day string) T {
		mu.Lock()
		defer mu.Unlock()
		if day != last {
			v, last = f(day), day
		}
		return v
	}
}

func dayStart(day string) time.Time {
	t, _ := time.ParseInLocation(time.DateOnly, day, time.Local)
	return t
}

// planTasks is the day's plan, dropped tasks left out.
func planTasks(ctx context.Context, st *store.Store, day string) ([]nudge.PlanTask, error) {
	items, err := st.Plan(ctx, day)
	if err != nil {
		return nil, err
	}
	tasks, err := st.Tasks(ctx, dayStart(day))
	if err != nil {
		return nil, err
	}
	var out []nudge.PlanTask
	for _, it := range items {
		i := slices.IndexFunc(tasks, func(t store.Task) bool { return t.ID == it.TaskID })
		if i < 0 {
			continue
		}
		t := tasks[i]
		out = append(out, nudge.PlanTask{ID: t.ID, Key: t.Key, Title: t.Title, Deferrals: it.Deferrals,
			Started: !it.Started.IsZero(), Done: !t.Done.IsZero()})
	}
	return out, nil
}

// stalledTickets lists open tickets worked on in the last stalledWindow days, but not on day, with when.
func stalledTickets(ctx context.Context, st *store.Store, day string) ([]nudge.Stale, error) {
	from := dayStart(day)
	tasks, err := st.Tasks(ctx, from)
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, t := range tasks {
		if t.Key != "" && t.Done.IsZero() {
			keys = append(keys, t.Key)
		}
	}
	last, err := st.LastWorked(ctx, keys, from.AddDate(0, 0, -stalledWindow), from)
	if err != nil {
		return nil, err
	}
	var out []nudge.Stale
	for _, t := range tasks {
		if l, ok := last[t.Key]; ok && t.Done.IsZero() {
			out = append(out, nudge.Stale{ID: t.ID, Key: t.Key, Title: t.Title, Last: l})
		}
	}
	return out, nil
}

// answeredBefore lists prompt ids answered for good before day.
func answeredBefore(ctx context.Context, st *store.Store, day string) (map[string]bool, error) {
	from := dayStart(day)
	evs, err := st.EventsOfKind(ctx, "nudge", "dismiss", from.AddDate(0, 0, -answersWindow))
	if err != nil {
		return nil, err
	}
	evs = slices.DeleteFunc(evs, func(e event.Event) bool { return !e.TS.Before(from) })
	out := map[string]bool{}
	for id, a := range nudge.Answers(evs) {
		if a.Choice != "later" {
			out[id] = true
		}
	}
	return out, nil
}

// applyEffect makes the plan change an answer asked for, on the day of now.
func applyEffect(ctx context.Context, st *store.Store, eff nudge.Effect, now time.Time) error {
	if eff.Do == "drop" {
		return st.DropTask(ctx, eff.Task, now)
	}
	day := now.Format(time.DateOnly)
	if err := st.CarryOver(ctx, day); err != nil {
		return err
	}
	items, err := st.Plan(ctx, day)
	if err != nil {
		return err
	}
	var ids []int64
	for _, it := range items {
		if it.TaskID != eff.Task {
			ids = append(ids, it.TaskID)
		}
	}
	if eff.Do == "first" {
		ids = append([]int64{eff.Task}, ids...)
	} else {
		ids = append(ids, eff.Task)
	}
	return st.SetPlan(ctx, day, ids)
}

// applyEffects makes the plan changes that answers in a batch of events ask for.
func (d *Daemon) applyEffects(st *store.Store, evs []event.Event) {
	for _, e := range evs {
		if eff, ok := nudge.EffectOf(e); ok {
			if err := applyEffect(context.Background(), st, eff, e.TS); err != nil {
				d.Log.Warn("could not change the plan as answered", "task", eff.Task, "do", eff.Do, "err", err)
			}
		}
	}
}
