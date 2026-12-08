package attrib

import (
	"testing"

	"github.com/jmeekerdev/niriban/internal/config"
)

func TestRulesFirstMatchWinsWithCaptures(t *testing.T) {
	rs, err := compileRules([]config.Rule{
		{AppID: `^org\.keepassxc`, Ignore: true},
		{URL: `^https://wiki\.corp/(\w+)`, Title: `^(Runbook)`, Label: "Wiki: $1 (${2})", Task: "WIKI-1"},
		{Title: `standup`, Label: "Standup"},
	})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		s      subject
		want   ruleResult
		wantOK bool
	}{
		{subject{AppID: "org.keepassxc.KeePassXC"}, ruleResult{Ignore: true}, true},
		{subject{URL: "https://wiki.corp/ops/page", Title: "Runbook x"}, ruleResult{Label: "Wiki: ops (Runbook)", Task: "WIKI-1"}, true},
		{subject{URL: "https://wiki.corp/ops/page", Title: "daily standup"}, ruleResult{Label: "Standup"}, true},
		{subject{AppID: "foot", Title: "zsh"}, ruleResult{}, false},
	}
	for _, c := range cases {
		got, ok := rs.apply(c.s)
		if ok != c.wantOK || got != c.want {
			t.Errorf("apply(%+v) = %+v %v, want %+v %v", c.s, got, ok, c.want, c.wantOK)
		}
	}
}

func TestRulesRejectBadPatterns(t *testing.T) {
	if _, err := compileRules([]config.Rule{{Title: "("}}); err == nil {
		t.Fatal("bad regex accepted")
	}
	if _, err := compileRules([]config.Rule{{Label: "x"}}); err == nil {
		t.Fatal("rule without a pattern accepted")
	}
}
