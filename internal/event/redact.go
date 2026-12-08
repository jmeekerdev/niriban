package event

import (
	"fmt"
	"net/url"
	"regexp"
)

const redacted = "[REDACTED]"

// builtinRedactions are applied before any user pattern; replacements may reference capture groups.
var builtinRedactions = []struct{ re, repl string }{
	{`(?i)(authorization:\s*)(?:(?:bearer|basic|token)\s+)?[^\s"']+`, "${1}" + redacted},
	{`(?i)\b([A-Za-z0-9_.-]*(?:password|passwd|secret|token|api[_-]?key|access[_-]?key)[A-Za-z0-9_.-]*\s*[=:]\s*)("[^"]*"|'[^']*'|\S+)`, "${1}" + redacted},
	{`(?i)(--?(?:[A-Za-z0-9]+-)*(?:password|passwd|secret|token|api-?key)\s+)("[^"]*"|'[^']*'|\S+)`, "${1}" + redacted},
	{`([A-Za-z][A-Za-z0-9+.-]*://)[^/\s:@]+:[^/\s@]+@`, "${1}" + redacted + "@"},
	{`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`, redacted},
	{`\bgh[pousr]_[A-Za-z0-9]{36,}\b`, redacted},
	{`\bgithub_pat_[A-Za-z0-9_]{22,}`, redacted},
	{`\bxox[abposr]-[A-Za-z0-9-]{10,}`, redacted},
	{`\bsk-(?:ant-)?[A-Za-z0-9_-]{20,}`, redacted},
	{`\beyJ[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}`, redacted},
	{`(\b(?:mysql|mariadb|mysqldump|mysqladmin)\b[^|;&]*?\s-p)[^\s|;&]+`, "${1}" + redacted},
	{`(\bsshpass\s+-p\s*)\S+`, "${1}" + redacted},
}

// Redactor scrubs secrets from free-text fields before storage.
type Redactor struct {
	rules []rule
}

type rule struct {
	re   *regexp.Regexp
	repl string
}

// NewRedactor compiles the built-in rules plus user patterns (whole matches are replaced).
func NewRedactor(userPatterns []string) (*Redactor, error) {
	r := &Redactor{}
	for _, b := range builtinRedactions {
		r.rules = append(r.rules, rule{regexp.MustCompile(b.re), b.repl})
	}
	for _, p := range userPatterns {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("redact pattern %q: %w", p, err)
		}
		r.rules = append(r.rules, rule{re, redacted})
	}
	return r, nil
}

// String returns s with every secret-like substring replaced.
func (r *Redactor) String(s string) string {
	for _, ru := range r.rules {
		s = ru.re.ReplaceAllString(s, ru.repl)
	}
	return s
}

// textFields are free-text fields that may carry secrets.
var textFields = map[string][]string{
	"shell":  {"cmd"},
	"claude": {"prompt"},
}

// Apply scrubs an event in place: free-text fields are redacted and browser URLs reduced to origin + path.
func (r *Redactor) Apply(e *Event) {
	for _, f := range textFields[e.Source] {
		if s, ok := e.Data[f].(string); ok {
			e.Data[f] = r.String(s)
		}
	}
	if e.Source == "browser" {
		if s, ok := e.Data["url"].(string); ok {
			e.Data["url"] = StripURL(s)
		}
	}
}

// StripURL keeps only scheme, host and path; credentials, query and fragment are dropped.
func StripURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		return ""
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, Opaque: u.Opaque}).String()
}
