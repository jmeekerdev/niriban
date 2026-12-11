// Package attrib turns the raw event log into segments of time credited to contexts and tasks.
package attrib

import (
	"os"
	"os/user"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
)

// Confidence says how directly a segment's label was observed.
type Confidence int

const (
	Low Confidence = iota
	High
)

func (c Confidence) String() string {
	if c == High {
		return "high"
	}
	return "low"
}

// Context is what a moment looks like in human terms, with an optional task (e.g. a Jira key).
type Context struct {
	Label, Task string
	User        string // set when the window or shell belongs to another user, e.g. the AI user
	Meeting     bool
	Ignore      bool
	Manual      bool // credited by the user, not observed
	Confidence  Confidence
	Seen        Subject // the focused window the label came from, if any
}

// Segment is a span of time credited to one context.
type Segment struct {
	Start, End time.Time
	Context
}

func (s Segment) Duration() time.Duration { return s.End.Sub(s.Start) }

const (
	captureJoin  = 10 * time.Second // re-joins capture spans split by a browser snapshot
	audibleHold  = 2 * time.Minute  // audible-only meetings: bridge silences this long
	audibleMin   = 2 * time.Minute  // ...and need to span this long
	audibleSound = time.Minute      // ...with this much actual sound, so join/leave chimes don't count
)

// Options holds the compiled attribution settings.
type Options struct {
	DeadGap  time.Duration
	Owner    int              // the reporting user's UID; others are marked
	UserName func(int) string // UID → login name

	meetingURLs               []*regexp.Regexp
	browserApps, terminalApps []string
	rules                     *ruleSet
	jira                      jira
	names                     *memo[int]
}

// NewOptions compiles the attribution settings from the config.
func NewOptions(cfg config.Config) (*Options, error) {
	o := &Options{DeadGap: cfg.DeadGap.Duration, Owner: os.Getuid(), UserName: lookupUser, browserApps: cfg.BrowserApps, terminalApps: cfg.TerminalApps,
		jira: newJira(cfg.JiraProjects)}
	o.names = newMemo(64, func(uid int) string { return o.UserName(uid) })
	for _, p := range cfg.MeetingURLs {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, err
		}
		o.meetingURLs = append(o.meetingURLs, re)
	}
	var err error
	o.rules, err = newRuleSet(cfg.Rules, cfg.UserRules)
	return o, err
}

// otherUser names uid when it is a known user other than the owner, else "".
func (o *Options) otherUser(uid int) string {
	if uid < 0 || uid == o.Owner {
		return ""
	}
	return cmpOr(o.names.get(uid), "uid "+strconv.Itoa(uid))
}

func lookupUser(uid int) string {
	u, err := user.LookupId(strconv.Itoa(uid))
	if err != nil {
		return ""
	}
	return u.Username
}

func (o *Options) meetingURL(u string) bool {
	return slices.ContainsFunc(o.meetingURLs, func(re *regexp.Regexp) bool { return re.MatchString(u) })
}

type step struct {
	at  time.Time
	ctx Context
}

// replay evaluates every moment in [from, to), unmerged, including time that rules ignore.
func replay(evs []event.Event, from, to time.Time, opt *Options) []Segment {
	if len(evs) == 0 {
		return nil
	}
	w := newWorld(opt)
	mt := newMeetings(opt)
	mn := newManual()
	var (
		steps                []step
		hard, soft           []span
		idleAt, lockAt, slAt time.Time
		last                 = evs[0].TS
	)
	open := func(at *time.Time, t time.Time) {
		if at.IsZero() {
			*at = t
		}
	}
	shut := func(at *time.Time, t time.Time, into *[]span) {
		if !at.IsZero() {
			*into = append(*into, span{*at, t})
			*at = time.Time{}
		}
	}
	for _, e := range evs {
		if e.Source == "manual" && e.Kind == "entry" { // about the past: may be logged long after
			mn.apply(e)
			continue
		}
		if e.TS.Sub(last) > opt.DeadGap {
			hard = append(hard, span{last, e.TS})
		}
		last = e.TS
		switch e.Source + "." + e.Kind {
		case "idle.start":
			open(&idleAt, e.TS.Add(-time.Duration(num(e.Data, "since_sec"))*time.Second))
		case "idle.end":
			shut(&idleAt, e.TS, &soft)
		case "idle.lock":
			open(&lockAt, e.TS)
		case "idle.unlock":
			shut(&lockAt, e.TS, &soft)
		case "idle.sleep":
			open(&slAt, e.TS)
		case "idle.wake":
			shut(&slAt, e.TS, &hard)
		case "manual.start", "manual.stop":
			mn.apply(e)
		case "daemon.start": // a new run re-reports idle, lock and recording; anything still open is stale
			shut(&idleAt, e.TS, &soft)
			shut(&lockAt, e.TS, &soft)
			shut(&slAt, e.TS, &hard)
			clear(w.recording)
			mt.observe(e.TS, w)
		default:
			w.apply(e)
			if e.Source == "browser" || e.Source == "pipewire" {
				mt.observe(e.TS, w)
			}
		}
		if c := w.context(); len(steps) == 0 || steps[len(steps)-1].ctx != c {
			steps = append(steps, step{e.TS, c})
		}
	}
	end := to
	if last.After(end) {
		end = last
	}
	if end.Sub(last) > opt.DeadGap {
		hard = append(hard, span{last, end})
	}
	shut(&idleAt, end, &soft)
	shut(&lockAt, end, &soft)
	shut(&slAt, end, &hard)
	return pieces(steps, union(hard, 0), union(soft, 0), mt.finish(end, opt), mn.finish(end), from, to)
}

// Build replays events (oldest first, starting before from so state is known) and returns
// the merged segments within [from, to). Precedence per moment: dead time or sleep credit
// nothing; then a meeting; then idle or locked credit nothing; then the focused window's context.
// Manual timers and entries outrank all of these.
func Build(evs []event.Event, from, to time.Time, opt *Options) []Segment {
	return merge(replay(evs, from, to, opt))
}

// pieces evaluates each elementary interval between boundaries; uncredited ones are left out.
func pieces(steps []step, hard, soft spanSet, meets []meeting, manual []override, from, to time.Time) []Segment {
	bounds := []time.Time{from, to}
	for _, s := range steps {
		bounds = append(bounds, s.at)
	}
	for _, set := range [][]span{hard, soft} {
		for _, s := range set {
			bounds = append(bounds, s.start, s.end)
		}
	}
	for _, m := range meets {
		bounds = append(bounds, m.start, m.end)
	}
	for _, o := range manual {
		bounds = append(bounds, o.start, o.end)
	}
	bounds = slices.DeleteFunc(bounds, func(t time.Time) bool { return t.Before(from) || t.After(to) })
	slices.SortFunc(bounds, time.Time.Compare)
	bounds = slices.CompactFunc(bounds, time.Time.Equal)

	var out []Segment
	for i := 0; i+1 < len(bounds); i++ {
		c, ok := overrideAt(manual, bounds[i])
		if !ok {
			c = classify(bounds[i], steps, hard, soft, meets)
		}
		if c.Label != "" || c.Ignore {
			out = append(out, Segment{Start: bounds[i], End: bounds[i+1], Context: c})
		}
	}
	return out
}

// merge drops ignored time and joins touching pieces with the same context.
func merge(ps []Segment) []Segment {
	var out []Segment
	for _, p := range ps {
		if p.Ignore {
			continue
		}
		if n := len(out); n > 0 && out[n-1].End.Equal(p.Start) && sameContext(out[n-1].Context, p.Context) {
			if prev := &out[n-1]; p.Duration() > prev.Duration() {
				prev.Confidence, prev.Seen = p.Confidence, p.Seen // the longer piece decides
			}
			out[n-1].End = p.End
			continue
		}
		out = append(out, p)
	}
	return out
}

func classify(t time.Time, steps []step, hard, soft spanSet, meets []meeting) Context {
	if hard.contains(t) {
		return Context{}
	}
	for _, m := range meets {
		if !t.Before(m.start) && t.Before(m.end) {
			return m.context()
		}
	}
	if soft.contains(t) {
		return Context{}
	}
	i := sort.Search(len(steps), func(i int) bool { return steps[i].at.After(t) })
	if i == 0 {
		return Context{}
	}
	return steps[i-1].ctx
}

func sameContext(a, b Context) bool {
	return a.Label == b.Label && a.Task == b.Task && a.Meeting == b.Meeting && a.User == b.User && a.Manual == b.Manual
}
