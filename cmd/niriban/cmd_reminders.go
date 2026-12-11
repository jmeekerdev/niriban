package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/remind"
)

const remindersUsage = `usage:
  niriban reminders        print the daily goal and reminders as JSON
  niriban reminders set [JSON]   replace them with JSON (as printed), from the argument or stdin`

func runReminders(args []string) error {
	return reminders(args, os.Stdin, os.Stdout, config.DefaultPaths().RemindersFile())
}

func reminders(args []string, in io.Reader, out io.Writer, path string) error {
	switch {
	case len(args) == 0:
		s, saved, err := remind.Load(path)
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(struct {
			remind.Settings
			Saved bool `json:"saved"`
		}{s, saved})
	case len(args) == 2 && args[0] == "set":
		return reminders(args[:1], strings.NewReader(args[1]), out, path)
	case len(args) == 1 && args[0] == "set":
		var s struct {
			remind.Settings
			Saved bool `json:"saved"` // as printed; ignored
		}
		dec := json.NewDecoder(in)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&s); err != nil {
			return fmt.Errorf("reminders set: %w", err)
		}
		if s.Timed == nil {
			s.Timed = []remind.Timed{}
		}
		return remind.Save(path, s.Settings)
	}
	return errors.New(remindersUsage)
}
