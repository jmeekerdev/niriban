package tasks

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

// File is a local task file: a Markdown checklist, or todo.txt when it ends in .txt.
type File struct {
	path     string
	finishes bool
	now      func() time.Time
	mu       sync.Mutex
}

// NewFile reads tasks from path; finishes says whether Done on the board checks the item off.
func NewFile(path string, finishes bool, now func() time.Time) *File {
	if now == nil {
		now = time.Now
	}
	return &File{path: path, finishes: finishes, now: now}
}

func (f *File) Name() string          { return filepath.Base(f.path) }
func (f *File) Browse(string) string  { return "" }
func (f *File) Finishes() bool        { return f.finishes }
func (f *File) todoTxt() bool         { return strings.EqualFold(filepath.Ext(f.path), ".txt") }
func (f *File) Owns(key string) bool  { _, ok := f.find(key); return ok }
func (f *File) Mine() ([]Item, error) { es, _, err := f.read(); return itemsOf(es), err }

// entry is an open item and the line it sits on.
type entry struct {
	line int
	item Item
}

func itemsOf(es []entry) []Item {
	out := make([]Item, 0, len(es))
	for _, e := range es {
		out = append(out, e.item)
	}
	return out
}

func (f *File) read() ([]entry, []string, error) {
	b, err := os.ReadFile(f.path)
	if err != nil {
		return nil, nil, err
	}
	lines := strings.Split(string(b), "\n")
	parse := parseMarkdown
	if f.todoTxt() {
		parse = parseTodoTxt
	}
	es := parse(lines)
	seen := map[string]int{}
	for i := range es {
		k := slug(es[i].item.Summary)
		if seen[k]++; seen[k] > 1 {
			k = fmt.Sprintf("%s-%d", k, seen[k])
		}
		es[i].item.Key, es[i].item.Source = k, f.Name()
	}
	return es, lines, nil
}

func (f *File) find(key string) (int, bool) {
	es, _, err := f.read()
	if err != nil {
		return 0, false
	}
	for _, e := range es {
		if e.item.Key == key {
			return e.line, true
		}
	}
	return 0, false
}

// Finish checks the item off in the file, rewriting it in place.
func (f *File) Finish(key string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	es, lines, err := f.read()
	if err != nil {
		return "", err
	}
	for _, e := range es {
		if e.item.Key != key {
			continue
		}
		if f.todoTxt() {
			lines[e.line] = doneTodoTxt(lines[e.line], f.now())
		} else {
			lines[e.line] = doneMarkdown(lines[e.line])
		}
		return "done", replace(f.path, []byte(strings.Join(lines, "\n")))
	}
	return "", fmt.Errorf("%s: no open item %s", f.Name(), key)
}

// replace writes b over path's target through a temporary file, keeping its permissions.
func replace(path string, b []byte) error {
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	fi, err := os.Stat(target)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(fi.Mode().Perm()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

var (
	mdItem    = regexp.MustCompile(`^(\s*[-*+]\s+\[)([ xX])(\]\s+)(.*\S)\s*$`)
	mdHeading = regexp.MustCompile(`^#{1,6}\s+(.*?)[\s#]*$`)
)

func parseMarkdown(lines []string) []entry {
	var out []entry
	heading := ""
	for n, l := range lines {
		if m := mdHeading.FindStringSubmatch(l); m != nil {
			heading = m[1]
		} else if m := mdItem.FindStringSubmatch(l); m != nil && m[2] == " " {
			out = append(out, entry{n, Item{Summary: m[4], Status: heading}})
		}
	}
	return out
}

func doneMarkdown(l string) string {
	m := mdItem.FindStringSubmatchIndex(l)
	return l[:m[4]] + "x" + l[m[5]:]
}

var (
	txtPriority = regexp.MustCompile(`^\(([A-Z])\) `)
	txtDate     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} `)
)

func parseTodoTxt(lines []string) []entry {
	var out []entry
	for n, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "x ") {
			continue
		}
		it := Item{}
		if m := txtPriority.FindStringSubmatch(l); m != nil {
			it.Status, l = "("+m[1]+")", l[len(m[0]):]
		}
		it.Summary = strings.TrimSpace(txtDate.ReplaceAllString(l, ""))
		out = append(out, entry{n, it})
	}
	return out
}

// doneTodoTxt marks a line complete as todo.txt asks: "x DATE", with its priority kept as pri:X.
func doneTodoTxt(l string, now time.Time) string {
	cr := strings.HasSuffix(l, "\r")
	l = strings.TrimSpace(l)
	pri := ""
	if m := txtPriority.FindStringSubmatch(l); m != nil {
		pri, l = " pri:"+m[1], l[len(m[0]):]
	}
	out := "x " + now.Format(time.DateOnly) + " " + l + pri
	if cr {
		out += "\r"
	}
	return out
}

const slugMax = 30

// slug turns an item's text into a short "#words-like-this" key.
func slug(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	out := ""
	for _, w := range words {
		next := w
		if out != "" {
			next = out + "-" + w
		}
		if len(next) > slugMax && out != "" {
			break
		}
		out = next
	}
	if out == "" {
		out = "item"
	}
	return "#" + out
}
