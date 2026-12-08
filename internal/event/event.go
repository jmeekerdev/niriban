// Package event defines niriban's raw event model, wire format and ingest schemas.
package event

import (
	"encoding/json"
	"time"
)

// UnknownUID marks events whose sender UID is not known.
const UnknownUID = -1

// Event is one raw, timestamped fact from a collector; stored append-only.
type Event struct {
	TS     time.Time
	Source string
	Kind   string
	UID    int
	Data   map[string]any
}

// Wire is the JSON form clients send: one object per line on sockets.
type Wire struct {
	TSMs   int64          `json:"ts_ms,omitempty"`
	Source string         `json:"source"`
	Kind   string         `json:"kind"`
	Data   map[string]any `json:"data,omitempty"`
}

// MaxSkew is how far a client timestamp may drift from server time before it is replaced.
const MaxSkew = 10 * time.Minute

// FromWire converts a client message, clamping its timestamp to server time when out of range.
func FromWire(w Wire, uid int, now time.Time) Event {
	ts := now
	if w.TSMs > 0 {
		if c := time.UnixMilli(w.TSMs); c.After(now.Add(-MaxSkew)) && c.Before(now.Add(MaxSkew)) {
			ts = c
		}
	}
	data := w.Data
	if data == nil {
		data = map[string]any{}
	}
	return Event{TS: ts, Source: w.Source, Kind: w.Kind, UID: uid, Data: data}
}

// ToWire converts an event to its client form.
func (e Event) ToWire() Wire {
	return Wire{TSMs: e.TS.UnixMilli(), Source: e.Source, Kind: e.Kind, Data: e.Data}
}

// DataJSON encodes the event's data for storage.
func (e Event) DataJSON() ([]byte, error) {
	if e.Data == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(e.Data)
}
