package nudge

import (
	"fmt"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

// brief is how long other work or a gap may last without ending a stretch.
const brief = 5 * time.Minute

// long asks "still on it?" after a long unbroken stretch on one task.
func (c Config) long(in Input) (Prompt, bool) {
	n := len(in.Segments)
	if c.Long <= 0 || n == 0 || in.Current.Task == "" {
		return Prompt{}, false
	}
	last := in.Segments[n-1]
	from, ok := stretch(in.Segments, func(s attrib.Segment) bool { return s.Task == last.Task })
	if !ok || last.Task != in.Current.Task || in.Now.Sub(from) < c.Long {
		return Prompt{}, false
	}
	return Prompt{ID: fmt.Sprintf("long:%d", from.UnixMilli()), Kind: "long", From: from, Sec: secs(in.Now.Sub(from)),
		Task: &TaskRef{Key: last.Task, Title: last.Label}, Choices: choices["long"]}, true
}

// untasked asks what a stretch credited to no task was, offering the tickets worked on or planned today.
func (c Config) untasked(in Input, plan func() []PlanTask) (Prompt, bool) {
	cur := in.Current
	if c.Untasked <= 0 || cur.Task != "" || cur.Manual || in.choseToday(midnight(in.Now), "untasked:", "ignore") {
		return Prompt{}, false
	}
	from, ok := stretch(in.Segments, func(s attrib.Segment) bool { return s.Task == "" && !s.Meeting && !s.Manual })
	if !ok || in.Now.Sub(from) < c.Untasked {
		return Prompt{}, false
	}
	var opts []Choice
	seen := map[string]bool{}
	offer := func(key string) {
		if key != "" && !seen[key] && len(opts) < 2 {
			seen[key] = true
			opts = append(opts, Choice{ID: "task:" + key, Label: key})
		}
	}
	for _, t := range plan() {
		if !t.Done {
			offer(t.Key)
		}
	}
	for i := len(in.Segments) - 1; i >= 0; i-- {
		offer(in.Segments[i].Task)
	}
	if len(opts) == 0 {
		return Prompt{}, false
	}
	return Prompt{ID: fmt.Sprintf("untasked:%d", from.UnixMilli()), Kind: "untasked", From: from, Sec: secs(in.Now.Sub(from)),
		Choices: append(opts, choices["untasked"]...)}, true
}

// stretch is when the run of segments matching same that reaches the last one began;
// gaps and other work shorter than brief do not end it.
func stretch(segs []attrib.Segment, same func(attrib.Segment) bool) (time.Time, bool) {
	n := len(segs)
	if n == 0 || !same(segs[n-1]) {
		return time.Time{}, false
	}
	start := segs[n-1].Start
	edge := start
	for i := n - 2; i >= 0; i-- {
		s := segs[i]
		if edge.Sub(s.End) > brief {
			break
		}
		if same(s) {
			start = s.Start
		} else if s.Duration() >= brief {
			break
		}
		edge = s.Start
	}
	return start, true
}
