package attrib

import (
	"sync/atomic"

	"github.com/jmeekerdev/niriban/internal/config"
)

// ruleSet runs config.toml's rules, then the editable ones, which can be swapped while attribution runs.
type ruleSet struct {
	fixed rules
	user  atomic.Pointer[rules]
}

func newRuleSet(fixed, user []config.Rule) (*ruleSet, error) {
	f, err := compileRules(fixed)
	if err != nil {
		return nil, err
	}
	u, err := compileRules(user)
	if err != nil {
		return nil, err
	}
	rs := &ruleSet{fixed: f}
	rs.user.Store(&u)
	return rs, nil
}

func (rs *ruleSet) apply(s Subject) (ruleResult, bool) {
	if r, ok := rs.fixed.apply(s); ok {
		return r, ok
	}
	return rs.user.Load().apply(s)
}

// SetRules replaces the editable rules; on an error the old ones stay.
func (o *Options) SetRules(user []config.Rule) error {
	u, err := compileRules(user)
	if err == nil {
		o.rules.user.Store(&u)
	}
	return err
}

// WithRules is a copy of o with other editable rules, for previews.
func (o *Options) WithRules(user []config.Rule) (*Options, error) {
	u, err := compileRules(user)
	if err != nil {
		return nil, err
	}
	n := *o
	n.rules = &ruleSet{fixed: o.rules.fixed}
	n.rules.user.Store(&u)
	return &n, nil
}

// RuleMatch names the rule that decides a subject: its index in config.toml's rules (Fixed) or the editable ones.
type RuleMatch struct {
	Fixed bool `json:"fixed"`
	Index int  `json:"index"`
}

// Match reports which rule, if any, applies to s.
func (o *Options) Match(s Subject) (RuleMatch, bool) {
	if i := o.rules.fixed.index(s); i >= 0 {
		return RuleMatch{Fixed: true, Index: i}, true
	}
	if i := o.rules.user.Load().index(s); i >= 0 {
		return RuleMatch{Index: i}, true
	}
	return RuleMatch{}, false
}
