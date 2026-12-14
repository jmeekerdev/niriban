package live

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/report"
	"github.com/jmeekerdev/niriban/internal/store"
)

// Week is a Monday-to-Sunday report: totals per day and for the week.
type Week struct {
	From     string    `json:"from"`
	Days     []WeekDay `json:"days"`
	FocusSec int64     `json:"focus_sec"` // tracked time outside meetings and drop-ins
	Today
}

// WeekDay is one day's totals in a week.
type WeekDay struct {
	Day        string `json:"day"`
	TrackedSec int64  `json:"tracked_sec"`
	MeetingSec int64  `json:"meeting_sec"`
	PeopleSec  int64  `json:"people_sec"`
}

// WeekDays lists the dates of the week holding arg's day (as DayRange reads it), up to today.
func WeekDays(arg string, now time.Time) ([]string, error) {
	day, _, err := DayRange(arg, now)
	if err != nil {
		return nil, err
	}
	monday := day.AddDate(0, 0, -(int(day.Weekday())+6)%7)
	var days []string
	for d := monday; d.Before(now) && len(days) < 7; d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format(time.DateOnly))
	}
	return days, nil
}

// Weekly totals each day's segments and the week's.
func Weekly(days []string, segs [][]attrib.Segment, minReport time.Duration) Week {
	w := Week{Days: []WeekDay{}}
	if len(days) > 0 {
		w.From = days[0]
	}
	for i, day := range days {
		s := report.Summarize(segs[i], minReport)
		w.Days = append(w.Days, weekDay(day, s))
	}
	w.Today = Totals(report.Summarize(slices.Concat(segs...), minReport))
	w.FocusSec = w.TrackedSec - w.MeetingSec - w.PeopleSec
	return w
}

// LoadWeek attributes each day of the week holding arg's day from the store.
func LoadWeek(ctx context.Context, st *store.Store, arg string, now time.Time, opt *attrib.Options, minReport time.Duration) (Week, error) {
	days, err := WeekDays(arg, now)
	if err != nil {
		return Week{}, err
	}
	segs, err := loadDays(ctx, st, days, now, opt)
	if err != nil {
		return Week{}, err
	}
	return Weekly(days, segs, minReport), nil
}

func weekDay(day string, s report.Summary) WeekDay {
	return WeekDay{day, secs(s.Tracked), secs(s.Meetings), secs(s.People)}
}

// loadDays attributes each date from the store.
func loadDays(ctx context.Context, st *store.Store, days []string, now time.Time, opt *attrib.Options) ([][]attrib.Segment, error) {
	segs := make([][]attrib.Segment, len(days))
	for i, d := range days {
		from, to, err := DayRange(d, now)
		if err == nil {
			segs[i], err = Day(ctx, st, from, to, opt)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", d, err)
		}
	}
	return segs, nil
}
