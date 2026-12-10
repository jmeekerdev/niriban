package daemon

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/nudge"
	"github.com/jmeekerdev/niriban/internal/store"
)

func tempStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

var monday = time.Date(2026, 12, 7, 0, 0, 0, 0, time.Local)

func TestPlanTasksCountDeferralsAndSkipFinished(t *testing.T) {
	st, ctx := tempStore(t), context.Background()
	a, _ := st.AddTask(ctx, "OPS-1", "Keys", monday)
	b, _ := st.AddTask(ctx, "", "Ad hoc", monday)
	st.SetPlan(ctx, "2026-12-07", []int64{a.ID, b.ID})
	st.SetDone(ctx, b.ID, monday.Add(10*time.Hour))

	st.CarryOver(ctx, "2026-12-08")
	ps, err := planTasks(ctx, st, "2026-12-08")
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 1 || ps[0] != (nudge.PlanTask{ID: a.ID, Key: "OPS-1", Title: "Keys", Deferrals: 1}) {
		t.Fatalf("plan %+v", ps)
	}
}

func TestStalledTicketsAndEarlierAnswers(t *testing.T) {
	st, ctx := tempStore(t), context.Background()
	a, _ := st.AddTask(ctx, "OPS-1", "Keys", monday)
	st.AddTask(ctx, "OPS-2", "Never worked", monday)
	st.AddTask(ctx, "", "Ad hoc", monday)
	dismiss := func(ts time.Time, id, choice string) event.Event {
		return event.Event{TS: ts, Source: "nudge", Kind: "dismiss", Data: map[string]any{"id": id, "choice": choice}}
	}
	st.Insert(ctx,
		event.Event{TS: monday.Add(9 * time.Hour), Source: "niri", Kind: "focus", Data: map[string]any{"workspace_name": "OPS-1"}},
		dismiss(monday.Add(10*time.Hour), "defer:5:3", "keep"),
		dismiss(monday.Add(11*time.Hour), "drift:2026-12-07", "later"),
		dismiss(monday.AddDate(0, 0, 3), "defer:6:3", "keep"), // on the day asked about
	)
	thursday := "2026-12-10"
	s, err := stalledTickets(ctx, st, thursday)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 1 || s[0].ID != a.ID || s[0].Key != "OPS-1" || !s[0].Last.Equal(monday.Add(9*time.Hour)) {
		t.Fatalf("stalled %+v", s)
	}
	before, err := answeredBefore(ctx, st, thursday)
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 1 || !before["defer:5:3"] {
		t.Fatalf("before %v", before)
	}
}

func TestEffectsChangeTodaysPlan(t *testing.T) {
	st, ctx := tempStore(t), context.Background()
	a, _ := st.AddTask(ctx, "OPS-1", "a", monday)
	b, _ := st.AddTask(ctx, "OPS-2", "b", monday)
	c, _ := st.AddTask(ctx, "OPS-3", "c", monday)
	day := "2026-12-07"
	st.SetPlan(ctx, day, []int64{a.ID, b.ID})
	now := monday.Add(9 * time.Hour)

	ids := func() []int64 {
		items, _ := st.Plan(ctx, day)
		var out []int64
		for _, it := range items {
			out = append(out, it.TaskID)
		}
		return out
	}
	for _, step := range []struct {
		eff  nudge.Effect
		want []int64
	}{
		{nudge.Effect{Task: b.ID, Do: "first"}, []int64{b.ID, a.ID}},
		{nudge.Effect{Task: c.ID, Do: "plan"}, []int64{b.ID, a.ID, c.ID}},
	} {
		if err := applyEffect(ctx, st, step.eff, now); err != nil {
			t.Fatal(err)
		}
		if got := ids(); !slices.Equal(got, step.want) {
			t.Fatalf("%+v: plan %v, want %v", step.eff, got, step.want)
		}
	}
	if err := applyEffect(ctx, st, nudge.Effect{Task: a.ID, Do: "drop"}, now); err != nil {
		t.Fatal(err)
	}
	if ps, _ := planTasks(ctx, st, day); len(ps) != 2 {
		t.Fatalf("dropped task still planned: %+v", ps)
	}
}
