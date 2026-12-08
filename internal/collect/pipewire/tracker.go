// Package pipewire reports which applications are recording (mic or camera), from `pw-dump --monitor`.
package pipewire

import (
	"slices"
	"strings"
)

// object is the part of a pw-dump entry we read; Info is null when the object was removed.
type object struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
	Info *struct {
		Props map[string]any `json:"props"`
	} `json:"info"`
}

// Change is one application starting or stopping capture.
type Change struct {
	App       string
	Capturing bool
}

// Tracker remembers the capture streams seen so far, by node id.
type Tracker struct {
	streams map[int64]string
}

// Apply folds in one pw-dump chunk and returns apps whose capture state flipped, sorted by name.
// full marks the first chunk of a pw-dump run, which lists the whole graph.
func (t *Tracker) Apply(objs []object, full bool) []Change {
	before := t.apps()
	if full || t.streams == nil {
		t.streams = map[int64]string{}
	}
	for _, o := range objs {
		switch {
		case o.Info == nil:
			delete(t.streams, o.ID)
		case o.Type != "PipeWire:Interface:Node" || o.Info.Props == nil:
			// not a node, or an update that leaves its props alone
		case captureApp(o.Info.Props) != "":
			t.streams[o.ID] = captureApp(o.Info.Props)
		default:
			delete(t.streams, o.ID)
		}
	}
	return diff(before, t.apps())
}

func (t *Tracker) apps() map[string]bool {
	out := map[string]bool{}
	for _, app := range t.streams {
		out[app] = true
	}
	return out
}

func diff(before, after map[string]bool) []Change {
	var out []Change
	for app := range before {
		if !after[app] {
			out = append(out, Change{app, false})
		}
	}
	for app := range after {
		if !before[app] {
			out = append(out, Change{app, true})
		}
	}
	slices.SortFunc(out, func(a, b Change) int { return strings.Compare(a.App, b.App) })
	return out
}

// captureApp names the application behind a recording stream node, or "" for any other node.
func captureApp(p map[string]any) string {
	class, _ := p["media.class"].(string)
	if class != "Stream/Input/Audio" && class != "Stream/Input/Video" {
		return ""
	}
	for _, k := range []string{"application.process.binary", "application.name", "node.name"} {
		if s, _ := p[k].(string); s != "" {
			return strings.ReplaceAll(strings.ToLower(s), " ", "-")
		}
	}
	return "unknown"
}
