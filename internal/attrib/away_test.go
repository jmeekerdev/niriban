package attrib

import (
	"testing"

	"github.com/jmeekerdev/niriban/internal/event"
)

func TestAwayMergesIdleLockAndSleep(t *testing.T) {
	evs := []event.Event{
		ev("09:10:00", "idle", "start", kv{"since_sec": int64(120)}), // idle since 09:08
		ev("09:12:00", "idle", "lock", nil),
		ev("09:20:00", "idle", "sleep", nil),
		ev("09:30:00", "idle", "wake", nil),
		ev("09:31:00", "idle", "unlock", nil),
		ev("09:31:05", "idle", "end", nil),
		ev("10:00:00", "idle", "lock", nil), // still locked at `to`
	}
	got := Away(evs, at("09:00:00"), at("10:20:00"))
	want := []Span{{at("09:08:00"), at("09:31:05")}, {at("10:00:00"), at("10:20:00")}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("away %v, want %v", got, want)
	}
}

func TestAwayClipsToRangeAndClosesOnDaemonStart(t *testing.T) {
	evs := []event.Event{
		ev("08:50:00", "idle", "lock", nil),
		ev("09:05:00", "daemon", "start", nil), // a restart re-reports state: the old lock is stale
		ev("09:40:00", "idle", "start", kv{}),
		ev("09:45:00", "idle", "end", nil),
	}
	got := Away(evs, at("09:00:00"), at("10:00:00"))
	want := []Span{{at("09:00:00"), at("09:05:00")}, {at("09:40:00"), at("09:45:00")}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("away %v, want %v", got, want)
	}
}

func TestLockedListsOnlyLocks(t *testing.T) {
	evs := []event.Event{
		ev("09:10:00", "idle", "start", kv{"since_sec": int64(120)}),
		ev("09:12:00", "idle", "lock", nil),
		ev("09:31:00", "idle", "unlock", nil),
		ev("09:31:05", "idle", "end", nil),
		ev("10:00:00", "idle", "lock", nil),
	}
	got := Locked(evs, at("09:00:00"), at("10:20:00"))
	want := []Span{{at("09:12:00"), at("09:31:00")}, {at("10:00:00"), at("10:20:00")}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("locked %v, want %v", got, want)
	}
}
