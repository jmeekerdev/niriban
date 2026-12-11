package web

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
)

// filesWindow records 30 minutes in a file manager up to the rig's now.
func filesWindow(t *testing.T, r *rig) {
	t.Helper()
	ctx := context.Background()
	start := r.now.Add(-30 * time.Minute)
	r.srv.Store.Insert(ctx, event.Event{TS: start, Source: "niri", Kind: "focus", UID: os.Getuid(),
		Data: map[string]any{"app_id": "org.gnome.Nautilus", "title": "Files", "pid": 5}})
	for at := start; !at.After(r.now); at = at.Add(time.Minute) {
		r.srv.Store.Insert(ctx, event.Event{TS: at, Source: "daemon", Kind: "heartbeat", UID: os.Getuid(), Data: map[string]any{}})
	}
}

func rulesRig(t *testing.T) (*rig, *int) {
	r := newRig(t)
	refreshed := 0
	r.srv.RulesFile = filepath.Join(t.TempDir(), "rules.toml")
	r.srv.FixedRules = []config.Rule{{AppID: "^org\\.keepassxc", Ignore: true}}
	r.srv.OnRules = func() { refreshed++ }
	return r, &refreshed
}

func TestRulesListsFixedAndEditable(t *testing.T) {
	r, _ := rulesRig(t)
	r.srv.UserRules = []config.Rule{{Title: "x", Label: "X"}}
	var got Rules
	if code := r.do(t, "GET", "/api/rules", "", &got); code != 200 {
		t.Fatalf("code %d", code)
	}
	if len(got.Fixed) != 1 || !got.Fixed[0].Ignore || len(got.Rules) != 1 || got.Rules[0].Label != "X" || got.File != r.srv.RulesFile {
		t.Fatalf("got %+v", got)
	}
}

func TestSaveRulesWritesTheFileAndAppliesThem(t *testing.T) {
	r, refreshed := rulesRig(t)
	filesWindow(t, r)
	if code := r.do(t, "PUT", "/api/rules", `{"rules":[{"title":"("}]}`, nil); code != 400 {
		t.Fatalf("bad pattern: %d", code)
	}
	if _, err := os.Stat(r.srv.RulesFile); err == nil || *refreshed != 0 {
		t.Fatal("a bad rule was saved")
	}
	var got Rules
	if code := r.do(t, "PUT", "/api/rules", `{"rules":[{"app_id":"Nautilus","label":"Filing"}]}`, &got); code != 200 {
		t.Fatalf("save: %d", code)
	}
	if len(got.Rules) != 1 || *refreshed != 1 {
		t.Fatalf("got %+v, refreshed %d", got, *refreshed)
	}
	saved, err := config.LoadRules(r.srv.RulesFile)
	if err != nil || len(saved) != 1 || saved[0].Label != "Filing" {
		t.Fatalf("file: %+v %v", saved, err)
	}
	var d Day
	r.do(t, "GET", "/api/day?date=2027-01-04", "", &d)
	if len(d.Segments) != 1 || d.Segments[0].Label != "Filing" {
		t.Fatalf("day after save: %+v", d.Segments)
	}
}

func TestPreviewShowsWhatADraftWouldChange(t *testing.T) {
	r, refreshed := rulesRig(t)
	filesWindow(t, r)
	var p Preview
	if code := r.do(t, "POST", "/api/rules/preview", `{"rules":[{"app_id":"Nautilus","label":"Filing"}],"days":1}`, &p); code != 200 {
		t.Fatalf("preview: %d", code)
	}
	if len(p.Windows) != 1 {
		t.Fatalf("windows: %+v", p.Windows)
	}
	w := p.Windows[0]
	if w.AppID != "org.gnome.Nautilus" || w.Before.Label != "App: org.gnome.Nautilus" || w.After.Label != "Filing" ||
		w.Rule == nil || w.Rule.Fixed || w.Rule.Index != 0 || w.Sec != 1800 {
		t.Fatalf("window: %+v", w)
	}
	if len(p.Totals) != 1 || p.Totals[0].Windows != 1 || p.Totals[0].Sec != 1800 {
		t.Fatalf("totals: %+v", p.Totals)
	}
	var d Day
	r.do(t, "GET", "/api/day?date=2027-01-04", "", &d)
	if d.Segments[0].Label != "App: org.gnome.Nautilus" || *refreshed != 0 {
		t.Fatal("a preview changed the live rules")
	}
	if code := r.do(t, "POST", "/api/rules/preview", `{"rules":[{"label":"no pattern"}]}`, nil); code != 400 {
		t.Fatalf("bad draft: %d", code)
	}
}

func TestDaySegmentsCarryTheWindowSeen(t *testing.T) {
	r, _ := rulesRig(t)
	filesWindow(t, r)
	var d Day
	r.do(t, "GET", "/api/day?date=2027-01-04", "", &d)
	if s := d.Segments[0].Seen; s == nil || s.AppID != "org.gnome.Nautilus" || !strings.Contains(s.Title, "Files") {
		t.Fatalf("seen: %+v", d.Segments[0])
	}
}
