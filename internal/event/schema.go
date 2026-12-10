package event

import (
	"fmt"
	"math"
)

type fieldType int

const (
	tString fieldType = iota
	tInt
	tBool
	tIntList
)

const (
	maxStringLen = 4096
	maxListLen   = 64
)

type fields map[string]fieldType

// schemas lists every ingestable source → kind → allowed fields. Fields are optional; unknown ones are rejected.
var schemas = map[string]map[string]fields{
	"idle": {
		"start":  {"since_sec": tInt},
		"end":    {},
		"sleep":  {},
		"wake":   {},
		"lock":   {},
		"unlock": {},
	},
	"shell": {
		"start": {"cmd": tString, "cwd": tString, "repo": tString, "host": tString, "user": tString,
			"shell": tString, "shell_pid": tInt, "task": tString, "ancestors": tIntList},
		"end": {"status": tInt, "cwd": tString, "repo": tString, "host": tString, "user": tString,
			"shell": tString, "shell_pid": tInt, "task": tString, "ancestors": tIntList},
	},
	"claude": {
		"session_start": claudeFields,
		"prompt":        claudeFields,
		"stop":          claudeFields,
		"session_end":   claudeFields,
	},
	"browser": {
		"tab":         browserTab,
		"audible":     browserTab,
		"focus":       {"window_id": tInt},
		"interaction": {"window_id": tInt, "tab_id": tInt},
		"snapshot":    {"focused_window_id": tInt},
		"media":       {"window_id": tInt, "tab_id": tInt, "capturing": tBool},
	},
	"pipewire": {
		"capture": {"app": tString, "capturing": tBool},
	},
	"manual": { // the user's own timer and corrections, from `niriban track`
		"start": manualFields,
		"stop":  {},
		"entry": {"from_ms": tInt, "to_ms": tInt, "label": tString, "task": tString, "meeting": tBool, "ignore": tBool},
	},
	"nudge": { // answers to prompts, from `niriban nudge`
		"dismiss": {"id": tString, "choice": tString},
	},
	"sync": {
		"job_result": {"job_id": tString, "status": tString, "error": tString, "url": tString},
	},
}

var manualFields = fields{"label": tString, "task": tString, "meeting": tBool}

var claudeFields = fields{"session_id": tString, "cwd": tString, "repo": tString, "prompt": tString,
	"reason": tString, "task": tString, "ancestors": tIntList}

var browserTab = fields{"window_id": tInt, "tab_id": tInt, "url": tString, "title": tString,
	"audible": tBool, "incognito": tBool}

// Validate checks an event's source, kind and data against the ingest schema.
// JSON numbers arrive as float64; valid integers are normalised to int64 in place.
func Validate(e *Event) error {
	kinds, ok := schemas[e.Source]
	if !ok {
		return fmt.Errorf("unknown source %q", e.Source)
	}
	allowed, ok := kinds[e.Kind]
	if !ok {
		return fmt.Errorf("unknown kind %q for source %q", e.Kind, e.Source)
	}
	for name, v := range e.Data {
		ft, ok := allowed[name]
		if !ok {
			return fmt.Errorf("%s.%s: unknown field %q", e.Source, e.Kind, name)
		}
		norm, err := check(ft, v)
		if err != nil {
			return fmt.Errorf("%s.%s.%s: %w", e.Source, e.Kind, name, err)
		}
		e.Data[name] = norm
	}
	return nil
}

func check(ft fieldType, v any) (any, error) {
	switch ft {
	case tString:
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("want string")
		}
		if len(s) > maxStringLen {
			return nil, fmt.Errorf("string longer than %d", maxStringLen)
		}
		return s, nil
	case tBool:
		if _, ok := v.(bool); !ok {
			return nil, fmt.Errorf("want bool")
		}
		return v, nil
	case tInt:
		return toInt(v)
	case tIntList:
		list, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("want list")
		}
		if len(list) > maxListLen {
			return nil, fmt.Errorf("list longer than %d", maxListLen)
		}
		out := make([]any, len(list))
		for i, item := range list {
			n, err := toInt(item)
			if err != nil {
				return nil, err
			}
			out[i] = n
		}
		return out, nil
	}
	return nil, fmt.Errorf("unhandled type")
}

func toInt(v any) (int64, error) {
	switch n := v.(type) {
	case int64:
		return n, nil
	case int:
		return int64(n), nil
	case float64:
		if n != math.Trunc(n) || math.Abs(n) > 1<<53 {
			return 0, fmt.Errorf("want integer")
		}
		return int64(n), nil
	}
	return 0, fmt.Errorf("want integer")
}
