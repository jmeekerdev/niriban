package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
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

// runMonth prints a month's day totals, or every day as JSON for front-ends.
func runMonth(args []string) error {
	fs := flag.NewFlagSet("month", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "print every day as JSON, with its longest contexts and tasks")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: niriban month [-json] [YYYY-MM]")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	cfg, opt, st, err := openReport()
	if err != nil {
		return err
	}
	defer st.Close()
	m, err := live.LoadMonth(context.Background(), st, fs.Arg(0), time.Now(), opt, time.Duration(cfg.MinReportMinutes)*time.Minute)
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(m)
	}
	writeMonth(os.Stdout, m)
	return nil
}

// writeMonth prints one line per day that has time: tracked, meetings and its longest task or context.
func writeMonth(w io.Writer, m live.Month) {
	month, _ := time.Parse("2006-01", m.Month)
	var tracked, meetings int64
	for _, d := range m.Days {
		tracked, meetings = tracked+d.TrackedSec, meetings+d.MeetingSec
	}
	if tracked == 0 {
		fmt.Fprintf(w, "%s   nothing recorded\n", month.Format("January 2006"))
		return
	}
	sec := func(n int64) string { return report.Dur(time.Duration(n) * time.Second) }
	fmt.Fprintf(w, "%s   tracked %s   meetings %s\n\n", month.Format("January 2006"), sec(tracked), sec(meetings))
	for _, d := range m.Days {
		if d.TrackedSec == 0 {
			continue
		}
		day, _ := time.Parse(time.DateOnly, d.Day)
		top := ""
		if items := append(slices.Clone(d.Tasks), d.Contexts...); len(items) > 0 {
			top = items[0].Name
		}
		fmt.Fprintf(w, "  %s  %6s  meetings %6s  %s\n", day.Format("Mon 02"), sec(d.TrackedSec), sec(d.MeetingSec), top)
	}
}

// openReport loads the config and opens the store for a report.
func openReport() (config.Config, *attrib.Options, *store.Store, error) {
	paths := config.DefaultPaths()
	cfg, err := config.Load(paths.ConfigFile())
	if err != nil {
		return cfg, nil, nil, err
	}
	opt, err := attrib.NewOptions(cfg)
	if err != nil {
		return cfg, nil, nil, err
	}
	st, err := store.Open(paths.DBFile())
	return cfg, opt, st, err
}

func daySegments(date string) (config.Config, time.Time, []attrib.Segment, error) {
	from, to, err := live.DayRange(date, time.Now())
	if err != nil {
		return config.Config{}, from, nil, err
	}
	cfg, opt, st, err := openReport()
	if err != nil {
		return cfg, from, nil, err
	}
	defer st.Close()
	segs, err := live.Day(context.Background(), st, from, to, opt)
	return cfg, from, segs, err
}
