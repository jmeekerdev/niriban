package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/jira"
	"github.com/jmeekerdev/niriban/internal/worklog"
)

const worklogUsage = `usage:
  niriban worklog [-date D] [-json]    the day's worklogs, one per ticket, next to what Jira already has
  niriban worklog post                 make Jira match approved worklogs, read as JSON on stdin
D is YYYY-MM-DD, today or yesterday. post takes the -json shape: {"date", "entries": [{"key",
"started", "seconds", "comment"}]}; seconds 0 removes niriban's worklog for that ticket and day.`

type worklogDeps struct {
	enabled bool
	step    time.Duration
	day     func(date string) (time.Time, []attrib.Segment, error) // the day's start and its segments
	api     func() (worklog.Remote, error)
	in      io.Reader
	out     io.Writer
}

func runWorklog(args []string) error {
	cfg, err := config.Load(config.DefaultPaths().ConfigFile())
	if err != nil {
		return err
	}
	j := cfg.Jira
	return worklogRun(&worklogDeps{
		enabled: j.Enabled(), step: time.Duration(j.WorklogRound) * time.Minute, in: os.Stdin, out: os.Stdout,
		day: func(date string) (time.Time, []attrib.Segment, error) {
			_, from, segs, err := daySegments(date)
			return from, segs, err
		},
		api: func() (worklog.Remote, error) {
			tok, err := j.Token()
			if err != nil {
				return nil, err
			}
			return jira.New(j.URL, j.Email, tok), nil
		},
	}, args)
}

func worklogRun(d *worklogDeps, args []string) error {
	post := len(args) > 0 && args[0] == "post"
	if post {
		args = args[1:]
	}
	fs := flag.NewFlagSet("worklog", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	date := fs.String("date", "", "day: YYYY-MM-DD, today or yesterday")
	asJSON := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		return errors.New(worklogUsage)
	}
	if !d.enabled {
		return errors.New("jira is not configured: set [jira] url, email and token_file in config.toml")
	}
	api, err := d.api()
	if err != nil {
		return err
	}
	if post {
		return postWorklogs(d, api)
	}
	from, segs, err := d.day(*date)
	if err != nil {
		return err
	}
	review := worklog.NewReview(api, from, from.AddDate(0, 0, 1), worklog.Draft(segs, d.step))
	if *asJSON {
		return json.NewEncoder(d.out).Encode(review)
	}
	writeReview(d.out, review, d.step)
	return nil
}

func postWorklogs(d *worklogDeps, api worklog.Remote) error {
	var in struct {
		Date    string         `json:"date"`
		Entries []worklog.Want `json:"entries"`
	}
	if err := json.NewDecoder(d.in).Decode(&in); err != nil {
		return fmt.Errorf("worklog post: %w", err)
	}
	from, err := time.ParseInLocation(time.DateOnly, in.Date, time.Local)
	if err != nil {
		return fmt.Errorf("worklog post: date: %w", err)
	}
	results := worklog.Post(api, from, from.AddDate(0, 0, 1), in.Entries)
	if err := json.NewEncoder(d.out).Encode(results); err != nil {
		return err
	}
	for _, r := range results {
		if r.Error != "" {
			return errors.New("some worklogs were not posted")
		}
	}
	return nil
}

func writeReview(w io.Writer, r worklog.Review, step time.Duration) {
	fmt.Fprintf(w, "%s worklogs, rounded to the nearest %s\n", r.Date, hm(step))
	if len(r.Entries) == 0 {
		fmt.Fprintln(w, "\nno time on tickets")
	}
	for _, e := range r.Entries {
		fmt.Fprintf(w, "\n%-10s %6s  %s\n", e.Key, hm(time.Duration(e.Seconds)*time.Second), e.Summary)
		note := "measured " + hm(time.Duration(e.MeasuredSec)*time.Second)
		if e.Logged != nil {
			note += ", logged " + hm(time.Duration(e.Logged.Seconds)*time.Second)
		}
		if e.OtherSec > 0 {
			note += ", logged elsewhere " + hm(time.Duration(e.OtherSec)*time.Second)
		}
		fmt.Fprintf(w, "%-10s %6s  (%s)\n", "", "", note)
		if e.Comment != "" {
			fmt.Fprintf(w, "%-10s %6s  %s\n", "", "", e.Comment)
		}
		if e.Error != "" {
			fmt.Fprintf(w, "%-10s %6s  ! %s\n", "", "", e.Error)
		}
	}
	if r.UnticketedSec > 0 {
		fmt.Fprintf(w, "\nnot on a ticket: %s\n", hm(time.Duration(r.UnticketedSec)*time.Second))
	}
}

// hm is a duration as 1h05m or 20m.
func hm(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	if m >= 60 {
		return fmt.Sprintf("%dh%02dm", m/60, m%60)
	}
	return fmt.Sprintf("%dm", m)
}
