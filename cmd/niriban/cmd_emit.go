package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/emit"
	"github.com/jmeekerdev/niriban/internal/event"
)

// runEmit never fails visibly: hooks must not break prompts or leak output into Claude's context.
func runEmit(args []string) error {
	if err := emitEvent(args, os.Stdin); err != nil && os.Getenv("NIRIBAN_DEBUG") != "" {
		fmt.Fprintln(os.Stderr, "niriban emit:", err)
	}
	return nil
}

func emitEvent(args []string, stdin io.Reader) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: emit shell|idle|claude ...")
	}
	w, err := buildEvent(args[0], args[1:], stdin)
	if err != nil {
		return err
	}
	p := config.DefaultPaths()
	return emit.Send(emit.SocketsFor(p.UserSocket(), p.SharedSocket()), w)
}

func buildEvent(source string, args []string, stdin io.Reader) (event.Wire, error) {
	switch source {
	case "shell":
		if len(args) == 0 {
			return event.Wire{}, fmt.Errorf("usage: emit shell start|end [flags]")
		}
		fs := flag.NewFlagSet("emit shell", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		a := emit.ShellArgs{Kind: args[0]}
		fs.StringVar(&a.Cmd, "cmd", "", "command line")
		fs.StringVar(&a.Shell, "shell", "", "shell name")
		fs.IntVar(&a.ShellPID, "pid", 0, "shell PID")
		fs.IntVar(&a.Status, "status", 0, "exit status")
		if err := fs.Parse(args[1:]); err != nil {
			return event.Wire{}, err
		}
		return emit.ShellEvent(emit.CurrentEnv(), a)
	case "idle":
		if len(args) == 0 {
			return event.Wire{}, fmt.Errorf("usage: emit idle start|end|sleep|wake|lock|unlock")
		}
		fs := flag.NewFlagSet("emit idle", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		since := fs.Int("since-sec", 0, "seconds idle before this event")
		if err := fs.Parse(args[1:]); err != nil {
			return event.Wire{}, err
		}
		return emit.IdleEvent(args[0], *since), nil
	case "claude":
		return emit.ClaudeEvent(emit.CurrentEnv(), stdin, os.Getppid())
	}
	return event.Wire{}, fmt.Errorf("unknown emit source %q", source)
}
