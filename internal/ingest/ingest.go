// Package ingest accepts events from local clients, validates and redacts them, and hands them to a sink.
package ingest

import (
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

// Policy names a listener and the event sources it may accept.
type Policy struct {
	Name    string
	Sources map[string]bool
}

// UserPolicy is for the private per-user socket: every ingestable source.
var UserPolicy = Policy{Name: "user", Sources: map[string]bool{
	"idle": true, "shell": true, "claude": true, "browser": true, "sync": true, "manual": true, "nudge": true,
}}

// SharedPolicy is for the group-writable socket used by the sandbox/agent user.
var SharedPolicy = Policy{Name: "shared", Sources: map[string]bool{"shell": true, "claude": true, "sync": true}}

// BrowserPolicy is for the extension's HTTP endpoint.
var BrowserPolicy = Policy{Name: "http", Sources: map[string]bool{"browser": true}}

// ErrQueueFull is returned when the sink cannot take more events.
var ErrQueueFull = errors.New("ingest queue full")

// Ingester validates, redacts and forwards events without ever blocking a client.
type Ingester struct {
	redactor *event.Redactor
	sink     chan<- event.Event
	now      func() time.Time
	log      *slog.Logger
	rejected atomic.Int64
	dropped  atomic.Int64
}

// New builds an Ingester that forwards accepted events to sink.
func New(redactor *event.Redactor, sink chan<- event.Event, log *slog.Logger) *Ingester {
	return &Ingester{redactor: redactor, sink: sink, now: time.Now, log: log}
}

// Accept checks a wire event against the policy and schema, then queues it.
func (in *Ingester) Accept(p Policy, w event.Wire, uid int) error {
	if !p.Sources[w.Source] {
		in.rejected.Add(1)
		return fmt.Errorf("source %q not allowed on %s", w.Source, p.Name)
	}
	e := event.FromWire(w, uid, in.now())
	if err := event.Validate(&e); err != nil {
		in.rejected.Add(1)
		return err
	}
	in.redactor.Apply(&e)
	select {
	case in.sink <- e:
		return nil
	default:
		in.dropped.Add(1)
		return ErrQueueFull
	}
}

// Stats reports how many events were rejected or dropped since start.
func (in *Ingester) Stats() (rejected, dropped int64) {
	return in.rejected.Load(), in.dropped.Load()
}
