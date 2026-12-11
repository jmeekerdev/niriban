package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/emit"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/nudge"
)

const nudgeUsage = `usage:
  niriban nudge answer [-note TEXT] [-min N] ID CHOICE
ID comes from a prompt in the state stream; its choices list the answers, such as
away people|meeting|break|ignore, eod done, long yes|fix, untasked task:KEY|fix|ignore,
drift board|fine, defer first|drop|keep, stalled plan|drop|keep, and later|today for the last five.`

func runNudge(args []string) error {
	ws, err := nudgeEvents(args)
	if err != nil {
		return err
	}
	return emit.Send([]string{config.DefaultPaths().UserSocket()}, ws...)
}

func nudgeEvents(args []string) ([]event.Wire, error) {
	if len(args) == 0 || args[0] != "answer" {
		return nil, errors.New(nudgeUsage)
	}
	fs := flag.NewFlagSet("nudge answer", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	note := fs.String("note", "", "a few words about it (away people|meeting)")
	mins := fs.Int("min", 0, "minutes to log from the absence's start (away people|meeting); 0 logs all of it")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 2 {
		return nil, fmt.Errorf("nudge answer: want ID and CHOICE\n%s", nudgeUsage)
	}
	return nudge.Answer(fs.Arg(0), fs.Arg(1), nudge.Reply{Note: *note, Min: *mins}, time.Now())
}
