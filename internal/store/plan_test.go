package store

import (
	"context"
	"testing"
	"time"
)

func planIDs(t *testing.T, s *Store, day string) []int64 {
	t.Helper()
	items, err := s.Plan(context.Background(), day)
	if err != nil {
		t.Fatal(err)
	}
	ids := []int64{}
	for _, it := range items {
		ids = append(ids, it.TaskID)
	}
	return ids
}

func TestTicketTaskIsUpsertedByKey(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	now := time.UnixMilli(1_800_000_000_000)
	a, err := s.AddTask(ctx, "OPS-1", "Old title", now)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.AddTask(ctx, "OPS-1", "New title", now)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID || b.Title != "New title" {
		t.Fatalf("upsert: %+v then %+v", a, b)
	}
	c, _ := s.AddTask(ctx, "", "Ad-hoc", now)
	d, _ := s.AddTask(ctx, "", "Ad-hoc", now)
	if c.ID == d.ID || c.Key != "" {
		t.Fatalf("ad-hoc tasks are never merged: %+v %+v", c, d)
	}
}

func TestSetPlanKeepsOrderAndStart(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	now := time.UnixMilli(1_800_000_000_000)
	a, _ := s.AddTask(ctx, "", "a", now)
	b, _ := s.AddTask(ctx, "", "b", now)
	c, _ := s.AddTask(ctx, "", "c", now)
	if err := s.SetPlan(ctx, "2027-01-04", []int64{a.ID, b.ID, c.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(ctx, "2027-01-04", b.ID, now); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlan(ctx, "2027-01-04", []int64{c.ID, b.ID}); err != nil {
		t.Fatal(err)
	}
	items, _ := s.Plan(ctx, "2027-01-04")
	if len(items) != 2 || items[0].TaskID != c.ID || items[1].TaskID != b.ID || !items[1].Started.Equal(now) {
		t.Fatalf("plan: %+v", items)
	}
}

func TestStartAppendsTaskToPlan(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	now := time.UnixMilli(1_800_000_000_000)
	a, _ := s.AddTask(ctx, "", "a", now)
	b, _ := s.AddTask(ctx, "", "b", now)
	s.SetPlan(ctx, "2027-01-04", []int64{a.ID})
	if err := s.Start(ctx, "2027-01-04", b.ID, now); err != nil {
		t.Fatal(err)
	}
	if got := planIDs(t, s, "2027-01-04"); len(got) != 2 || got[1] != b.ID {
		t.Fatalf("plan: %v", got)
	}
}

func TestCarryOverBringsUnfinishedTasksOnce(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	now := time.UnixMilli(1_800_000_000_000)
	a, _ := s.AddTask(ctx, "", "a", now)
	b, _ := s.AddTask(ctx, "", "b", now)
	c, _ := s.AddTask(ctx, "", "c", now)
	s.SetPlan(ctx, "2027-01-01", []int64{a.ID})
	s.SetPlan(ctx, "2027-01-04", []int64{a.ID, b.ID, c.ID})
	s.SetDone(ctx, b.ID, now)
	s.DropTask(ctx, c.ID, now)

	if err := s.CarryOver(ctx, "2027-01-05"); err != nil {
		t.Fatal(err)
	}
	items, _ := s.Plan(ctx, "2027-01-05")
	if len(items) != 1 || items[0].TaskID != a.ID || items[0].Deferrals != 2 {
		t.Fatalf("carried: %+v", items)
	}
	s.SetPlan(ctx, "2027-01-05", nil) // removing it sticks: no second carry-over
	s.CarryOver(ctx, "2027-01-05")
	if got := planIDs(t, s, "2027-01-05"); len(got) != 0 {
		t.Fatalf("carried twice: %v", got)
	}
}

func TestTasksHidesDroppedAndOldDone(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	day := time.Date(2027, 1, 4, 0, 0, 0, 0, time.Local)
	a, _ := s.AddTask(ctx, "", "open", day)
	b, _ := s.AddTask(ctx, "", "done yesterday", day)
	c, _ := s.AddTask(ctx, "", "done today", day)
	d, _ := s.AddTask(ctx, "", "dropped", day)
	s.SetDone(ctx, b.ID, day.Add(-time.Hour))
	s.SetDone(ctx, c.ID, day.Add(time.Hour))
	s.DropTask(ctx, d.ID, day)
	tasks, err := s.Tasks(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || tasks[0].ID != a.ID || tasks[1].ID != c.ID || tasks[1].Done.IsZero() {
		t.Fatalf("tasks: %+v", tasks)
	}
	if err := s.Reopen(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if tasks, _ = s.Tasks(ctx, day); !tasks[1].Done.IsZero() {
		t.Fatalf("reopen: %+v", tasks[1])
	}
}

func TestPlanningDroppedTicketRevivesIt(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	now := time.UnixMilli(1_800_000_000_000)
	a, _ := s.AddTask(ctx, "OPS-2", "x", now)
	s.SetDone(ctx, a.ID, now)
	s.DropTask(ctx, a.ID, now)
	b, _ := s.AddTask(ctx, "OPS-2", "x", now)
	if !b.Done.IsZero() || b.ID != a.ID {
		t.Fatalf("revived: %+v", b)
	}
	tasks, _ := s.Tasks(ctx, now)
	if len(tasks) != 1 {
		t.Fatalf("tasks: %+v", tasks)
	}
}

func TestOpenPlannedCountsUnfinishedTasks(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	now := time.UnixMilli(1_800_000_000_000)
	a, _ := s.AddTask(ctx, "", "a", now)
	b, _ := s.AddTask(ctx, "", "b", now)
	c, _ := s.AddTask(ctx, "", "c", now)
	s.SetPlan(ctx, "2027-01-04", []int64{a.ID, b.ID, c.ID})
	s.SetDone(ctx, b.ID, now)
	s.DropTask(ctx, c.ID, now)
	if n, err := s.OpenPlanned(ctx, "2027-01-04"); err != nil || n != 1 {
		t.Fatalf("open %d, %v", n, err)
	}
	if n, _ := s.OpenPlanned(ctx, "2027-01-05"); n != 0 {
		t.Fatalf("other day %d", n)
	}
}
