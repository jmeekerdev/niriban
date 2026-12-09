package main

import (
	"context"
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
	from, to, err := live.DayRange(date, time.Now())
	if err != nil {
		return cfg, from, nil, err
	}
	st, err := store.Open(paths.DBFile())
	if err != nil {
		return cfg, from, nil, err
	}
	defer st.Close()
	segs, err := live.Day(context.Background(), st, from, to, opt)
	return cfg, from, segs, err
}
