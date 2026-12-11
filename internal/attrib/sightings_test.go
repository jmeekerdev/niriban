package attrib

import (
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
)

func wikiDay() ([]event.Event, time.Time, time.Time) {
	evs := log("09:00:00", "09:30:00",
		ev("09:09:58", "browser", "focus", kv{"window_id": 1}),
		tabEv("09:09:59", "tab", 7, "https://wiki.corp/ops/runbook", "Runbook", false),
		brave("09:10:00", "Runbook"),
		tabEv("09:20:00", "tab", 8, "https://bank.example/home", "Bank", false),
		brave("09:20:01", "Bank"),
	)
	return evs, at("09:00:00"), at("09:30:00")
}

func TestUserRulesRunAfterConfigRulesAndSwapLive(t *testing.T) {
	evs, from, to := wikiDay()
	o := opts(t, func(c *config.Config) {
		c.Rules = []config.Rule{{URL: `^https://bank\.`, Ignore: true}}
		c.UserRules = []config.Rule{{URL: `^https://bank\.`, Label: "Money"}}
	})
	check(t, Build(evs, from, to, o), "09:10:00-09:20:00 Web: wiki.corp")
	if err := o.SetRules([]config.Rule{{URL: `^https://wiki\.corp/(\w+)`, Label: "Wiki: $1"}}); err != nil {
		t.Fatal(err)
	}
	check(t, Build(evs, from, to, o), "09:10:00-09:20:00 Wiki: ops")
	if err := o.SetRules([]config.Rule{{Title: "("}}); err == nil {
		t.Fatal("bad pattern accepted")
	}
	check(t, Build(evs, from, to, o), "09:10:00-09:20:00 Wiki: ops")
}

func TestWithRulesLeavesTheOriginalAlone(t *testing.T) {
	evs, from, to := wikiDay()
	o := opts(t, nil)
	n, err := o.WithRules([]config.Rule{{Title: "^Bank$", Ignore: true}})
	if err != nil {
		t.Fatal(err)
	}
	check(t, Build(evs, from, to, n), "09:10:00-09:20:00 Web: wiki.corp")
	check(t, Build(evs, from, to, o), "09:10:00-09:20:00 Web: wiki.corp", "09:20:00-09:30:00 Web: bank.example")
}

func TestSightingsTotalFocusTimePerWindowIncludingIgnored(t *testing.T) {
	evs, from, to := wikiDay()
	o := opts(t, func(c *config.Config) { c.UserRules = []config.Rule{{Title: "^Bank$", Ignore: true}} })
	got := Sightings(evs, from, to, o)
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	bank, wiki := got[0], got[1] // equal times sort by URL
	if wiki.Subject != (Subject{AppID: "brave-browser", URL: "https://wiki.corp/ops/runbook", Title: "Runbook"}) ||
		wiki.Label != "Web: wiki.corp" || wiki.Dur != 10*time.Minute {
		t.Errorf("wiki: %+v", wiki)
	}
	if bank.Subject.Title != "Bank" || !bank.Ignore || bank.Dur != 10*time.Minute {
		t.Errorf("bank: %+v", bank)
	}
}

func TestMatchNamesTheRuleThatWins(t *testing.T) {
	o := opts(t, func(c *config.Config) {
		c.Rules = []config.Rule{{AppID: "^foot$", Label: "T"}}
		c.UserRules = []config.Rule{{Title: "x"}, {URL: "wiki", Label: "W"}}
	})
	if m, ok := o.Match(Subject{AppID: "foot", Title: "x"}); !ok || !m.Fixed || m.Index != 0 {
		t.Errorf("fixed: %+v %v", m, ok)
	}
	if m, ok := o.Match(Subject{URL: "https://wiki"}); !ok || m.Fixed || m.Index != 1 {
		t.Errorf("user: %+v %v", m, ok)
	}
	if _, ok := o.Match(Subject{AppID: "kitty"}); ok {
		t.Error("matched nothing")
	}
}

func TestMergedSegmentsKeepTheLongestWindowSeen(t *testing.T) {
	evs := log("09:00:00", "09:30:00",
		ev("09:00:00", "niri", "focus", kv{"app_id": "org.gnome.Nautilus", "title": "a", "pid": 5}),
		ev("09:05:00", "niri", "focus", kv{"app_id": "org.gnome.Nautilus", "title": "b", "pid": 5}),
	)
	segs := Build(evs, at("09:00:00"), at("09:30:00"), opts(t, nil))
	if len(segs) != 1 || segs[0].Seen.Title != "b" {
		t.Fatalf("got %+v", segs)
	}
}
