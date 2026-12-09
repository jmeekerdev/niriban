package attrib

import (
	"fmt"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

// A long day: tabs come and go (ids never reused), mixed with window focus and heartbeats.
func BenchmarkBuildDayWithTabChurn(b *testing.B) {
	o := opts(&testing.T{}, nil)
	start := at("08:00:00")
	const n = 6000
	var evs []event.Event
	for i := range n {
		ts := start.Add(time.Duration(i) * 10 * time.Hour / n)
		var e event.Event
		switch i % 3 {
		case 0:
			e = event.Event{TS: ts, Source: "browser", Kind: "tab", Data: kv{"window_id": 1, "tab_id": i, "url": fmt.Sprintf("https://x.test/%d", i), "title": "page"}}
		case 1:
			e = event.Event{TS: ts, Source: "niri", Kind: "focus", Data: kv{"app_id": "brave-browser", "title": "page - Brave", "pid": 200}}
		default:
			e = event.Event{TS: ts, Source: "daemon", Kind: "heartbeat", Data: kv{}}
		}
		evs = append(evs, e)
	}
	b.ResetTimer()
	for range b.N {
		Build(evs, start, start.Add(10*time.Hour), o)
	}
}
