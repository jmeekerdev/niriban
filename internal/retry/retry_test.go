package retry

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestLoopRetriesThenStopsOnPermanent(t *testing.T) {
	calls := 0
	stop := errors.New("unsupported")
	err := Loop(context.Background(), quiet, "w", func(context.Context) error {
		calls++
		if calls == 2 {
			return Permanent(stop)
		}
		return errors.New("transient")
	})
	if err != stop || calls != 2 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestLoopEndsWithContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := Loop(ctx, quiet, "w", func(ctx context.Context) error {
		<-ctx.Done()
		return errors.New("closed")
	})
	if err != nil {
		t.Fatalf("err=%v", err)
	}
}
