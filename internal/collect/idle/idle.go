// Package idle supervises swayidle (ext-idle-notify) and routes its callbacks back as idle events.
package idle

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"time"
)

// Runner keeps a swayidle process alive for the daemon's lifetime.
type Runner struct {
	Command []string // e.g. ["swayidle", "-w"]; empty disables idle detection
	Self    string   // absolute path of the niriban binary
	Timeout time.Duration
	Log     *slog.Logger
}

// Args returns the full swayidle command line.
func (r *Runner) Args() []string {
	secs := int(r.Timeout.Seconds())
	emit := func(rest string) string { return shellQuote(r.Self) + " emit idle " + rest }
	return append(append([]string{}, r.Command...),
		"timeout", fmt.Sprint(secs), emit(fmt.Sprintf("start --since-sec %d", secs)),
		"resume", emit("end"),
		"before-sleep", emit("sleep"),
		"after-resume", emit("wake"),
		"lock", emit("lock"),
		"unlock", emit("unlock"),
	)
}

// Run starts swayidle and restarts it with backoff until ctx ends.
func (r *Runner) Run(ctx context.Context) {
	if len(r.Command) == 0 {
		r.Log.Info("idle detection disabled (swayidle_command is empty)")
		return
	}
	if _, err := exec.LookPath(r.Command[0]); err != nil {
		r.Log.Warn("idle detection unavailable", "err", err)
		return
	}
	backoff := time.Second
	for ctx.Err() == nil {
		args := r.Args()
		started := time.Now()
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		err := cmd.Run()
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) > time.Minute {
			backoff = time.Second
		}
		r.Log.Warn("swayidle exited; restarting", "err", err, "in", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
