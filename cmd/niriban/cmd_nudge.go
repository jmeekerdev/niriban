package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/emit"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/nudge"
)

const nudgeUsage = `usage:
  niriban nudge answer [-note TEXT] ID CHOICE
ID comes from a prompt in the state stream. Choices: away people|meeting|break|ignore, eod done.`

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
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 2 {
		return nil, fmt.Errorf("nudge answer: want ID and CHOICE\n%s", nudgeUsage)
	}
	return nudge.Answer(fs.Arg(0), fs.Arg(1), *note)
}
