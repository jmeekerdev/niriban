package live

import (
	"context"
	"fmt"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/report"
	"github.com/jmeekerdev/niriban/internal/store"
)

const (
	monthLayout = "2006-01"
	monthTop    = 3 // contexts and tasks kept per day
)

// Month is each day's totals for a calendar month, up to today.
type Month struct {
	Month string     `json:"month"`
	Days  []MonthDay `json:"days"`
}

// MonthDay is one day's totals with its longest contexts and tasks.
type MonthDay struct {
	WeekDay
	Contexts []Total `json:"contexts"`
	Tasks    []Total `json:"tasks"`
}

// MonthDays lists the dates of a YYYY-MM month (this month when empty), up to today.
func MonthDays(arg string, now time.Time) ([]string, error) {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	if arg != "" {
		m, err := time.ParseInLocation(monthLayout, arg, now.Location())
		if err != nil {
			return nil, err
		}
		if m.After(first) {
			return nil, fmt.Errorf("%s has not happened yet", arg)
		}
		first = m
	}
	var days []string
	for d := first; d.Month() == first.Month() && !d.After(now); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format(time.DateOnly))
	}
	return days, nil
}

// Monthly totals each day's segments; days are dates of one month.
func Monthly(days []string, segs [][]attrib.Segment, minReport time.Duration) Month {
	m := Month{Days: []MonthDay{}}
	if len(days) > 0 {
		m.Month = days[0][:len(monthLayout)]
	}
	for i, day := range days {
		s := report.Summarize(segs[i], minReport)
		// Summarize puts Unassigned last; it is not a task.
		if n := len(s.Tasks); n > 0 && s.Tasks[n-1].Name == report.Unassigned {
			s.Tasks = s.Tasks[:n-1]
		}
		m.Days = append(m.Days, MonthDay{weekDay(day, s), totals(top(s.Contexts)), totals(top(s.Tasks))})
	}
	return m
}

func top(ts []report.Total) []report.Total { return ts[:min(monthTop, len(ts))] }

// LoadMonth attributes each day of a YYYY-MM month (this month when empty) from the store.
func LoadMonth(ctx context.Context, st *store.Store, arg string, now time.Time, opt *attrib.Options, minReport time.Duration) (Month, error) {
	days, err := MonthDays(arg, now)
	if err != nil {
		return Month{}, err
	}
	segs, err := loadDays(ctx, st, days, now, opt)
	if err != nil {
		return Month{}, err
	}
	return Monthly(days, segs, minReport), nil
}
