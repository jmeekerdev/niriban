package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/tasks"
)

const tasksUsage = `usage:
  niriban tasks [-json]      open items from Jira and your task files ([tasks] files in config.toml)
  niriban tasks done KEY     mark one done where it came from: Jira moves it to Done, a file checks it off`

func runTasks(args []string) error {
	cfg, err := config.Load(config.DefaultPaths().ConfigFile())
	if err != nil {
		return err
	}
	return tasksRun(tasks.FromConfig(cfg), os.Stdout, args)
}

func tasksRun(ss tasks.Sources, out io.Writer, args []string) error {
	if len(args) > 0 && args[0] == "done" {
		if len(args) != 2 {
			return errors.New(tasksUsage)
		}
		return tasksDone(ss, out, args[1])
	}
	fs := flag.NewFlagSet("tasks", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asJSON := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		return errors.New(tasksUsage)
	}
	items, status := ss.Mine()
	for _, s := range status {
		if s.Error != "" {
			fmt.Fprintf(os.Stderr, "niriban: %s: %s\n", s.Name, s.Error)
		}
	}
	if *asJSON {
		return json.NewEncoder(out).Encode(items)
	}
	if len(ss) == 0 {
		fmt.Fprintln(out, "No task sources: set [jira] or [tasks] files in config.toml.")
		return nil
	}
	tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, i := range items {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", i.Key, i.Summary, i.Status, i.Source)
	}
	return tw.Flush()
}

func tasksDone(ss tasks.Sources, out io.Writer, key string) error {
	s := ss.Find(key)
	if s == nil {
		return fmt.Errorf("tasks done: no source has an open %s", key)
	}
	status, err := s.Finish(key)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: %s in %s\n", key, status, s.Name())
	return nil
}
