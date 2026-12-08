// Package retry reruns long-lived workers with exponential backoff.
package retry

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

const (
	initialDelay = time.Second
	maxDelay     = 30 * time.Second
	healthyRun   = time.Minute // a run at least this long resets the delay
)

type permanent struct{ err error }

func (p permanent) Error() string { return p.err.Error() }
func (p permanent) Unwrap() error { return p.err }

// Permanent marks an error that should stop Loop instead of being retried.
func Permanent(err error) error { return permanent{err} }

// Loop calls run until ctx ends or run returns a Permanent error, which Loop returns unwrapped.
func Loop(ctx context.Context, log *slog.Logger, name string, run func(context.Context) error) error {
	delay := initialDelay
	for ctx.Err() == nil {
		started := time.Now()
		err := run(ctx)
		if ctx.Err() != nil {
			return nil
		}
		var p permanent
		if errors.As(err, &p) {
			return p.err
		}
		if time.Since(started) >= healthyRun {
			delay = initialDelay
		}
		log.Warn(name+" stopped; retrying", "err", err, "in", delay)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		delay = min(delay*2, maxDelay)
	}
	return nil
}
