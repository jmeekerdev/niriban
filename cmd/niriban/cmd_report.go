package main

import (
	"context"
	"errors"
	"flag"
	"os"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/live"
	"github.com/jmeekerdev/niriban/internal/report"
	"github.com/jmeekerdev/niriban/internal/store"
)

func runToday(args []string) error {
	fs := flag.NewFlagSet("today", flag.ExitOnError)
	date := fs.String("date", "", "day to report: YYYY-MM-DD, today or yesterday")
	fs.Parse(args)
	cfg, from, segs, err := daySegments(*date)
	if err != nil {
		return err
	}
	report.WriteToday(os.Stdout, report.Summarize(segs, time.Duration(cfg.MinReportMinutes)*time.Minute), from)
	return nil
}

func runTimeline(args []string) error {
	fs := flag.NewFlagSet("timeline", flag.ExitOnError)
	date := fs.String("date", "", "day to show: YYYY-MM-DD, today or yesterday")
	brief := fs.Duration("brief", time.Minute, "fold runs of segments shorter than this")
	asJSON := fs.Bool("json", false, "print every segment as JSON, unfolded")
	fs.Parse(args)
	_, _, segs, err := daySegments(*date)
	if err != nil {
		return err
	}
	if *asJSON {
		return report.WriteTimelineJSON(os.Stdout, segs)
	}
	report.WriteTimeline(os.Stdout, segs, *brief)
	return nil
}

func daySegments(date string) (config.Config, time.Time, []attrib.Segment, error) {
	paths := config.DefaultPaths()
	cfg, err := config.Load(paths.ConfigFile())
	if err != nil {
		return cfg, time.Time{}, nil, err
	}
	opt, err := attrib.NewOptions(cfg)
	if err != nil {
		return cfg, time.Time{}, nil, err
	}
	from, to, err := dayRange(date, time.Now())
	if err != nil {
		return cfg, from, nil, err
	}
	st, err := store.Open(paths.DBFile())
	if err != nil {
		return cfg, from, nil, err
	}
	defer st.Close()
	evs, err := st.Events(context.Background(), from.Add(-live.Lookback), to)
	if err != nil {
		return cfg, from, nil, err
	}
	late, err := st.EventsOfKind(context.Background(), "manual", "entry", to) // corrections made after the day
	if err != nil {
		return cfg, from, nil, err
	}
	evs = append(evs, late...)
	return cfg, from, attrib.Build(evs, from, to, opt), nil
}

// dayRange returns local midnight to the next midnight, or to now for today.
func dayRange(arg string, now time.Time) (time.Time, time.Time, error) {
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
