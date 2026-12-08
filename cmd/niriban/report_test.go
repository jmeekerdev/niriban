package main

import (
	"testing"
	"time"
)

func TestDayRange(t *testing.T) {
	now := time.Date(2026, 12, 8, 15, 30, 0, 0, time.Local)
	mid := time.Date(2026, 12, 8, 0, 0, 0, 0, time.Local)
	cases := []struct {
		arg      string
		from, to time.Time
	}{
		{"", mid, now},
		{"today", mid, now},
		{"yesterday", mid.AddDate(0, 0, -1), mid},
		{"2026-12-01", time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local), time.Date(2026, 12, 2, 0, 0, 0, 0, time.Local)},
	}
	for _, c := range cases {
		from, to, err := dayRange(c.arg, now)
		if err != nil || !from.Equal(c.from) || !to.Equal(c.to) {
			t.Errorf("dayRange(%q) = %v %v %v, want %v %v", c.arg, from, to, err, c.from, c.to)
		}
	}
	if _, _, err := dayRange("2026-13-01", now); err == nil {
		t.Error("bad date accepted")
	}
	if _, _, err := dayRange("2026-12-09", now); err == nil {
		t.Error("future date accepted")
	}
}
