package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/emit"
	"github.com/jmeekerdev/niriban/internal/event"
)

const trackUsage = `usage:
  niriban track start [-task KEY] [-meeting] LABEL...   credit time from now until stop
  niriban track stop
  niriban track add -from TIME -to TIME [-task KEY] [-meeting] [-ignore] [LABEL...]
TIME is HH:MM (today), YYYY-MM-DD HH:MM, RFC 3339 or now. Manual time outranks everything observed.`

func runTrack(args []string) error {
	w, err := trackEvent(args, time.Now())
	if err != nil {
		return err
	}
	return emit.Send([]string{config.DefaultPaths().UserSocket()}, w)
}

func trackEvent(args []string, now time.Time) (event.Wire, error) {
	if len(args) == 0 {
		return event.Wire{}, errors.New(trackUsage)
	}
	fs := flag.NewFlagSet("track "+args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	task := fs.String("task", "", "task key, e.g. OPS-12")
	meeting := fs.Bool("meeting", false, "count it as a meeting")
	ignore := fs.Bool("ignore", false, "credit nothing for the span (add only)")
	from := fs.String("from", "", "start time (add only)")
	to := fs.String("to", "", "end time (add only)")
	if err := fs.Parse(args[1:]); err != nil {
		return event.Wire{}, fmt.Errorf("%w\n%s", err, trackUsage)
	}
	label := strings.Join(fs.Args(), " ")
	data := map[string]any{"label": label, "task": *task, "meeting": *meeting}

	switch args[0] {
	case "start":
		if label == "" && *task == "" {
			return event.Wire{}, errors.New("track start: give a label or -task")
		}
		return event.Wire{Source: "manual", Kind: "start", Data: data}, nil
	case "stop":
		return event.Wire{Source: "manual", Kind: "stop"}, nil
	case "add":
		f, err := parseTrackTime(*from, now)
		if err != nil {
			return event.Wire{}, fmt.Errorf("track add -from: %w", err)
		}
		t, err := parseTrackTime(*to, now)
		if err != nil {
			return event.Wire{}, fmt.Errorf("track add -to: %w", err)
		}
		if !t.After(f) {
			return event.Wire{}, errors.New("track add: -to must be after -from")
		}
		if label == "" && *task == "" && !*ignore {
			return event.Wire{}, errors.New("track add: give a label, -task or -ignore")
		}
		data["from_ms"], data["to_ms"], data["ignore"] = f.UnixMilli(), t.UnixMilli(), *ignore
		return event.Wire{Source: "manual", Kind: "entry", Data: data}, nil
	}
	return event.Wire{}, fmt.Errorf("unknown track command %q\n%s", args[0], trackUsage)
}

// parseTrackTime reads HH:MM as today, a local date and time, RFC 3339, or "now".
func parseTrackTime(s string, now time.Time) (time.Time, error) {
	switch {
	case s == "":
		return time.Time{}, errors.New("missing time")
	case s == "now":
		return now, nil
	}
	if t, err := time.ParseInLocation("15:04", s, now.Location()); err == nil {
		return time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, now.Location()), nil
	}
	for _, layout := range []string{"2006-01-02 15:04", "2006-01-02T15:04:05", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, s, now.Location()); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("can't read %q as a time", s)
}
