package attrib

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"github.com/jmeekerdev/niriban/internal/config"
)

// Subject is what rules match against: the window's app_id and its tab's URL and title (or the window title).
type Subject struct {
	AppID string `json:"app_id"`
	URL   string `json:"url,omitempty"`
	Title string `json:"title"`
}

type ruleResult struct {
	Label, Task string
	Ignore      bool
}

type rule struct {
	app, url, title *regexp.Regexp
	result          ruleResult
}

type rules []rule

// compileRules checks and compiles user label rules; each needs at least one pattern.
func compileRules(cfg []config.Rule) (rules, error) {
	out := make(rules, 0, len(cfg))
	for i, c := range cfg {
		r := rule{result: ruleResult{Label: c.Label, Task: c.Task, Ignore: c.Ignore}}
		var err error
		for _, p := range []struct {
			dst **regexp.Regexp
			src string
		}{{&r.app, c.AppID}, {&r.url, c.URL}, {&r.title, c.Title}} {
			if p.src == "" {
				continue
			}
			if *p.dst, err = regexp.Compile(p.src); err != nil {
				return nil, fmt.Errorf("rule %d: %w", i+1, err)
			}
		}
		if r.app == nil && r.url == nil && r.title == nil {
			return nil, fmt.Errorf("rule %d: %w", i+1, errors.New("needs app_id, url or title"))
		}
		out = append(out, r)
	}
	return out, nil
}

// apply returns the first matching rule's result; $N in label and task expands
// to capture groups numbered across app_id, url and title in that order.
func (rs rules) apply(s Subject) (ruleResult, bool) {
	for _, r := range rs {
		groups, ok := r.match(s)
		if !ok {
			continue
		}
		res := r.result
		res.Label, res.Task = expand(res.Label, groups), expand(res.Task, groups)
		return res, true
	}
	return ruleResult{}, false
}

// index is the first matching rule, or -1.
func (rs rules) index(s Subject) int {
	for i, r := range rs {
		if _, ok := r.match(s); ok {
			return i
		}
	}
	return -1
}

func (r rule) match(s Subject) ([]string, bool) {
	groups := []string{""}
	for _, p := range []struct {
		re *regexp.Regexp
		v  string
	}{{r.app, s.AppID}, {r.url, s.URL}, {r.title, s.Title}} {
		if p.re == nil {
			continue
		}
		m := p.re.FindStringSubmatch(p.v)
		if m == nil {
			return nil, false
		}
		groups = append(groups, m[1:]...)
	}
	return groups, true
}

var groupRef = regexp.MustCompile(`\$(\d+)|\$\{(\d+)\}`)

func expand(tmpl string, groups []string) string {
	return groupRef.ReplaceAllStringFunc(tmpl, func(ref string) string {
		m := groupRef.FindStringSubmatch(ref)
		n, _ := strconv.Atoi(m[1] + m[2])
		if n < len(groups) {
			return groups[n]
		}
		return ""
	})
}
