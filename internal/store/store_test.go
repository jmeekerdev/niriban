package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

func openTemp(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sub", "niriban.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, path
}

func TestOpenCreatesPrivateFileAndIsReopenable(t *testing.T) {
	s, path := openTemp(t)
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("db mode %v", st.Mode().Perm())
	}
	s.Close()
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	s2.Close()
}

func TestInsertAndQueryRange(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	base := time.UnixMilli(1_800_000_000_000)
	err := s.Insert(ctx,
		event.Event{TS: base, Source: "niri", Kind: "focus", UID: 1000, Data: map[string]any{"title": "a"}},
		event.Event{TS: base.Add(time.Minute), Source: "shell", Kind: "start", UID: 1001, Data: map[string]any{"cmd": "ls"}},
		event.Event{TS: base.Add(2 * time.Minute), Source: "niri", Kind: "focus", UID: 1000},
	)
	if err != nil {
		t.Fatal(err)
	}
	evs, err := s.Events(ctx, base, base.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 2 || evs[1].Data["cmd"] != "ls" || evs[1].UID != 1001 || !evs[0].TS.Equal(base) {
		t.Fatalf("events: %+v", evs)
	}
}

func TestLastSeenAndPrune(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	old := time.UnixMilli(1_700_000_000_000)
	now := old.Add(100 * 24 * time.Hour)
	s.Insert(ctx,
		event.Event{TS: old, Source: "shell", Kind: "start", UID: 1000},
		event.Event{TS: now, Source: "shell", Kind: "start", UID: 1000},
		event.Event{TS: now, Source: "shell", Kind: "start", UID: 1001},
	)
	seen, err := s.LastSeen(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || !seen[0].Last.Equal(now) {
		t.Fatalf("last seen: %+v", seen)
	}
	n, err := s.Prune(ctx, now.Add(-90*24*time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("prune: %d %v", n, err)
	}
}

func TestEventsOfKindSince(t *testing.T) {
	s, _ := openTemp(t)
	ctx := context.Background()
	base := time.UnixMilli(1_800_000_000_000)
	s.Insert(ctx,
		event.Event{TS: base, Source: "manual", Kind: "entry", Data: map[string]any{"label": "old"}},
		event.Event{TS: base.Add(time.Hour), Source: "manual", Kind: "stop"},
		event.Event{TS: base.Add(2 * time.Hour), Source: "manual", Kind: "entry", Data: map[string]any{"label": "late"}},
	)
	got, err := s.EventsOfKind(ctx, "manual", "entry", base.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Data["label"] != "late" {
		t.Fatalf("got %+v", got)
	}
}
