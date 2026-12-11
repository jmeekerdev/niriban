package wm

import (
	"slices"
	"strconv"
	"strings"
)

// ShellQuote joins argv into one sh command line, for compositors that exec through a shell.
func ShellQuote(argv []string) string {
	q := make([]string, len(argv))
	for i, a := range argv {
		q[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(q, " ")
}

// FreeNumber is the lowest positive number no workspace is named, to rename a released ticket workspace to.
func FreeNumber(ws []Workspace) string {
	for n := 1; ; n++ {
		s := strconv.Itoa(n)
		if !slices.ContainsFunc(ws, func(w Workspace) bool { return w.Name == s }) {
			return s
		}
	}
}

// ShellEscape is ShellQuote without quote marks: every special character is backslash-escaped,
// so the line survives sway's command parser, which keeps backslashes but trips on nested quotes.
func ShellEscape(argv []string) string {
	q := make([]string, len(argv))
	for i, a := range argv {
		var b strings.Builder
		for _, r := range a {
			if !(r == '-' || r == '_' || r == '.' || r == '/' || r == ':' || r == '=' || r == '@' || r == '%' || r == '+' || r == ',' ||
				'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || r > 127) {
				b.WriteByte('\\')
			}
			b.WriteRune(r)
		}
		if a == "" {
			b.WriteString("''")
		}
		q[i] = b.String()
	}
	return strings.Join(q, " ")
}
