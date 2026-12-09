package live

import (
	"context"
	"errors"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/store"
)

// DayRange returns local midnight to the next midnight, or to now for today.
func DayRange(arg string, now time.Time) (time.Time, time.Time, error) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	day := today
	switch arg {
	case "", "today":
	case "yesterday":
		day = today.AddDate(0, 0, -1)
	default:
		d, err := time.ParseInLocation(time.DateOnly, arg, now.Location())
		if err != nil {
			return day, day, err
		}
		day = d
	}
	if day.After(today) {
		return day, day, errors.New("that day has not happened yet")
	}
	end := day.AddDate(0, 0, 1)
	if end.After(now) {
		end = now
	}
	return day, end, nil
}

// Day attributes [from, to) from the store, including manual corrections logged after it.
func Day(ctx context.Context, st *store.Store, from, to time.Time, opt *attrib.Options) ([]attrib.Segment, error) {
	evs, err := st.Events(ctx, from.Add(-Lookback), to)
	if err != nil {
		return nil, err
	}
	late, err := st.EventsOfKind(ctx, "manual", "entry", to)
	if err != nil {
		return nil, err
	}
	return attrib.Build(append(evs, late...), from, to, opt), nil
}
