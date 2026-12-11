package attrib

import (
	"cmp"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

type focus struct {
	appID, title string
	workspace    string // workspace name; a ticket key credits everything on it
	empty        bool   // no window focused: only the workspace is known
	window, pid  int64
	uid          int
}

type tab struct {
	url, title         string
	meetingSite        bool // url matches meeting_url_patterns; cached since closed tabs are never dropped
	audible, capturing bool
	seen               time.Time     // last tab report; tabs of a killed browser are never closed, only go quiet
	since              time.Time     // when heard was last brought up to date
	heard              time.Duration // sound played since the browser started recording
}

// setAudible folds the sound played so far into heard before changing state.
func (t *tab) setAudible(on bool, at time.Time) {
	t.heard = t.heardBy(at)
	t.audible, t.since = on, at
}

func (t *tab) heardBy(at time.Time) time.Duration {
	if t.audible {
		return t.heard + at.Sub(t.since)
	}
	return t.heard
}

// proc is a shell or Claude session, linked to a terminal window through its ancestor PIDs.
type proc struct {
	ancestors []int64
	cwd, repo string
	task, cmd string
	running   bool
	uid       int
	last      time.Time
}

// world is the replayed state of the desktop: focused window, browser tabs, shells and Claude sessions.
type world struct {
	opt        *Options
	focus      *focus
	tabs       map[int64]*tab
	active     map[int64]int64 // browser window → active tab
	browserWin int64
	shown      map[int64]int64 // compositor window → browser window it last matched, for when tab titles change first
	shells     map[int64]*proc
	claude     map[string]*proc
	recording  map[string]bool // apps PipeWire shows capturing mic or camera
}

func newWorld(opt *Options) *world {
	return &world{opt: opt, tabs: map[int64]*tab{}, active: map[int64]int64{}, browserWin: -1, shown: map[int64]int64{},
		shells: map[int64]*proc{}, claude: map[string]*proc{}, recording: map[string]bool{}}
}

func (w *world) apply(e event.Event) {
	d := e.Data
	switch e.Source + "." + e.Kind {
	case "wm.focus", "niri.focus": // "niri" before compositors were pluggable
		w.focus = &focus{appID: str(d, "app_id"), title: str(d, "title"), workspace: str(d, "workspace_name"), window: num(d, "window_id"), pid: num(d, "pid"), uid: e.UID}
	case "wm.unfocus", "niri.unfocus":
		w.focus = nil
		if ws := str(d, "workspace_name"); ticketWorkspace(ws) != "" {
			w.focus = &focus{workspace: ws, empty: true, uid: e.UID}
		}
	case "pipewire.capture":
		was := w.browserRecording()
		if app := str(d, "app"); flag(d, "capturing") {
			w.recording[app] = true
		} else {
			delete(w.recording, app)
		}
		if !was && w.browserRecording() {
			for _, t := range w.tabs {
				t.heard, t.since = 0, e.TS
			}
		}
	case "browser.tab":
		w.active[num(d, "window_id")] = num(d, "tab_id")
		w.updateTab(d, e.TS)
	case "browser.audible":
		w.updateTab(d, e.TS)
	case "browser.focus":
		if id := num(d, "window_id"); id >= 0 { // -1: Brave lost focus, maybe to its own popup
			w.browserWin = id
		}
	case "browser.media":
		w.tab(num(d, "tab_id")).capturing = flag(d, "capturing")
	case "browser.snapshot":
		// The snapshot re-sends every audible and capturing tab right after.
		for _, t := range w.tabs {
			t.setAudible(false, e.TS)
			t.capturing = false
		}
		if id := num(d, "focused_window_id"); id >= 0 {
			w.browserWin = id
		}
	case "shell.start", "shell.end":
		p := w.shell(num(d, "shell_pid"))
		p.update(e)
		p.running = e.Kind == "start"
		if p.running {
			p.cmd = str(d, "cmd")
		}
	case "claude.session_start", "claude.prompt", "claude.stop", "claude.session_end":
		p := w.session(str(d, "session_id"))
		p.update(e)
		p.running = e.Kind != "session_end"
	}
}

// browserRecording reports whether a browser holds the mic or camera, as PipeWire sees it.
func (w *world) browserRecording() bool {
	for app := range w.recording {
		if isBrowser(app, w.opt.browserApps) {
			return true
		}
	}
	return false
}

// isBrowser matches a PipeWire app name ("brave", "google-chrome") against the browser app-id prefixes.
func isBrowser(app string, prefixes []string) bool {
	return hasPrefix(app, prefixes) || slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(p, app+"-") })
}

func (w *world) tab(id int64) *tab {
	t, ok := w.tabs[id]
	if !ok {
		t = &tab{}
		w.tabs[id] = t
	}
	return t
}

func (w *world) updateTab(d map[string]any, at time.Time) {
	t := w.tab(num(d, "tab_id"))
	if url := str(d, "url"); url != t.url { // a new tab starts with "", which is no meeting site
		t.url, t.meetingSite = url, w.opt.meetingURL(url)
	}
	t.title, t.seen = str(d, "title"), at
	t.setAudible(flag(d, "audible"), at)
}

// tabIDs lists tab ids in a fixed order, so results never depend on map iteration.
func (w *world) tabIDs() []int64 {
	ids := slices.Collect(maps.Keys(w.tabs))
	slices.Sort(ids)
	return ids
}

// callTab picks the meeting-site tab a recording browser is most likely in, or -1: the one that has
// played the most sound during the recording, else the last one reported (Slack sits open all day).
func (w *world) callTab(at time.Time) int64 {
	best := int64(-1)
	for id, t := range w.tabs {
		if !t.meetingSite {
			continue
		}
		if b := w.tabs[best]; best < 0 || w.louder(t, b, at) || (!w.louder(b, t, at) && id < best) { // ties: lowest id
			best = id
		}
	}
	return best
}

// huddle names the conversation of an open Slack huddle popup (an about:blank tab), or "".
func (w *world) huddle() string {
	for _, id := range w.tabIDs() {
		if t := w.tabs[id]; t.url == "about:" {
			if n := huddleName(t.title); n != "" {
				return n
			}
		}
	}
	return ""
}

func (w *world) louder(a, b *tab, at time.Time) bool {
	if ha, hb := a.heardBy(at), b.heardBy(at); ha != hb {
		return ha > hb
	}
	return a.seen.After(b.seen)
}

func (w *world) shell(pid int64) *proc {
	if w.shells[pid] == nil {
		w.shells[pid] = &proc{}
	}
	return w.shells[pid]
}

func (w *world) session(id string) *proc {
	if w.claude[id] == nil {
		w.claude[id] = &proc{}
	}
	return w.claude[id]
}

func (p *proc) update(e event.Event) {
	p.ancestors, p.cwd, p.repo, p.task, p.uid, p.last = ints(e.Data, "ancestors"), str(e.Data, "cwd"), str(e.Data, "repo"), str(e.Data, "task"), e.UID, e.TS
}

// where names a process's location: its git repo, else its directory.
func (p *proc) where() string {
	if p.repo != "" {
		return p.repo
	}
	if homeDir.MatchString(p.cwd) {
		return "~"
	}
	return path.Base(p.cwd)
}

var homeDir = regexp.MustCompile(`^(/home/[^/]+|/root)/?$`)

// context labels the focused window; rules run first, then the built-in browser, terminal and app labels.
func (w *world) context() Context {
	f := w.focus
	if f == nil {
		return Context{}
	}
	if f.empty {
		key := ticketWorkspace(f.workspace)
		return Context{Label: "Workspace " + key, Task: key, Confidence: High}
	}
	subj := Subject{AppID: f.appID, Title: f.title}
	uid := f.uid
	var c Context
	switch {
	case hasPrefix(f.appID, w.opt.browserApps):
		t, exact := w.tabFor(f)
		c = Context{Label: "Browser", Confidence: Low}
		if t != nil {
			subj.URL, subj.Title = t.url, t.title
			c.Label = browserLabel(t.url, t.title)
			if exact {
				c.Confidence = High
			}
		}
	case hasPrefix(f.appID, w.opt.terminalApps):
		c, uid = w.terminal(f)
	case f.appID == "":
		c = Context{Label: "App: unknown", Confidence: Low}
	default:
		c = Context{Label: "App: " + f.appID, Confidence: High}
	}
	c.Seen = subj
	if r, ok := w.opt.rules.apply(subj); ok {
		if r.Ignore {
			return Context{Ignore: true, Seen: subj}
		}
		c.Label = cmpOr(r.Label, c.Label)
		c.Task = cmpOr(r.Task, c.Task)
	}
	c.Task = cmp.Or(ticketWorkspace(f.workspace), c.Task, w.opt.jira.find(subj.URL+" "+subj.Title))
	if c.User = w.opt.otherUser(uid); c.User != "" {
		c.Label += " (" + c.User + ")"
	}
	return c
}

// tabFor finds the active tab whose title the browser window shows ("<tab title> - Brave"). Failing
// that, the active tab of the browser window it last matched (a tab title changed first), else of the focused one.
func (w *world) tabFor(f *focus) (*tab, bool) {
	title := f.title
	var best *tab
	bestWin := int64(-1)
	for win, id := range w.active {
		t := w.tabs[id]
		if t == nil || t.title == "" || (title != t.title && !strings.HasPrefix(title, t.title+" - ")) {
			continue
		}
		if best == nil || len(t.title) > len(best.title) || len(t.title) == len(best.title) && win == w.browserWin {
			best, bestWin = t, win
		}
	}
	if best != nil {
		w.shown[f.window] = bestWin
		return best, true
	}
	win, ok := w.shown[f.window]
	if !ok {
		win = w.browserWin
	}
	if id, ok := w.active[win]; ok {
		return w.tabs[id], false
	}
	return nil, false
}

// terminal labels a terminal window from the newest shell or Claude session running inside it,
// returning the UID that work runs as (the window's own when no shell is linked).
func (w *world) terminal(f *focus) (Context, int) {
	sh, cl := newestIn(w.shells, f.pid), newestIn(w.claude, f.pid)
	if cl != nil && !cl.running {
		cl = nil
	}
	if sh == nil && cl == nil {
		return Context{Label: "Terminal", Confidence: Low}, f.uid
	}
	if cl != nil && (sh == nil || !sh.last.After(cl.last)) {
		return Context{Label: "Claude Code: " + cl.where(), Task: cl.task, Confidence: High}, cl.uid
	}
	c := Context{Label: "Terminal: " + sh.where(), Task: sh.task, Confidence: High}
	if sh.running {
		prog, args := splitCommand(sh.cmd)
		if h := remoteHost(prog, args); h != "" {
			c.Label = "SSH: " + h
		} else if prog == "claude" {
			c.Label = "Claude Code: " + sh.where()
		}
	}
	return c, sh.uid
}

func newestIn[K comparable](procs map[K]*proc, pid int64) *proc {
	var best *proc
	for _, p := range procs {
		if slices.Contains(p.ancestors, pid) && (best == nil || p.last.After(best.last)) {
			best = p
		}
	}
	return best
}

func hasPrefix(s string, prefixes []string) bool {
	return s != "" && slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(s, p) })
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Event data arrives as JSON (float64 numbers) from the store, or as Go ints in tests.
func num(d map[string]any, k string) int64 {
	switch v := d[k].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	}
	return 0
}

func str(d map[string]any, k string) string { s, _ := d[k].(string); return s }

func flag(d map[string]any, k string) bool { b, _ := d[k].(bool); return b }

func ints(d map[string]any, k string) []int64 {
	var out []int64
	switch v := d[k].(type) {
	case []any:
		for _, x := range v {
			out = append(out, num(map[string]any{"": x}, ""))
		}
	case []int:
		for _, x := range v {
			out = append(out, int64(x))
		}
	}
	return out
}

// ticketWorkspace returns the key a workspace is named after ("OPS-12"), or "".
func ticketWorkspace(name string) string {
	if k := anyJira.find(name); k == name {
		return k
	}
	return ""
}
