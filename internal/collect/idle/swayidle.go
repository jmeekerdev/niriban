package idle

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/retry"
)

// Runner keeps a swayidle process alive; swayidle calls back into `niriban emit idle`.
// It honours idle inhibitors, so it is only a fallback for compositors without input-idle support.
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
		r.Log.Info("swayidle disabled (swayidle_command is empty)")
		return
	}
	if _, err := exec.LookPath(r.Command[0]); err != nil {
		r.Log.Warn("idle detection unavailable", "err", err)
		return
	}
	retry.Loop(ctx, r.Log, "swayidle", func(ctx context.Context) error {
		args := r.Args()
		return exec.CommandContext(ctx, args[0], args[1:]...).Run()
	})
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
