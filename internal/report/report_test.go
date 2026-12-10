package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
)

var t0 = time.Date(2026, 12, 8, 9, 0, 0, 0, time.Local)

func seg(startMin, endMin int, label, task string) attrib.Segment {
	return attrib.Segment{Start: t0.Add(time.Duration(startMin) * time.Minute), End: t0.Add(time.Duration(endMin) * time.Minute),
		Context: attrib.Context{Label: label, Task: task, Meeting: strings.HasPrefix(label, "Meeting"), Confidence: attrib.High}}
}

var segs = []attrib.Segment{
	seg(0, 60, "Terminal: niriban", ""),
	seg(60, 61, "Slack: #ops", ""),
	seg(61, 62, "Web: example.org", ""),
	seg(62, 92, "Meeting: Weekly ops sync", ""),
	seg(100, 175, "Jira OPS-7", "OPS-7"),
	seg(175, 190, "Terminal: niriban", "OPS-7"),
}

func TestToday(t *testing.T) {
	var b bytes.Buffer
	WriteToday(&b, Summarize(segs, 10*time.Minute), t0)
	want := `Tue 08 Dec 2026   09:00–12:10   tracked 3h02m   meetings 30m

Contexts
  1h15m  Terminal: niriban
  1h15m  Jira OPS-7
    30m  Meeting: Weekly ops sync
     2m  small stuff (2)

Tasks
  1h30m  OPS-7
  1h32m  Unassigned
`
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestTimelineFoldsBriefSegments(t *testing.T) {
	var b bytes.Buffer
	WriteTimeline(&b, segs, 5*time.Minute)
	want := `09:00–10:00   1h00m  Terminal: niriban
10:00–10:02      2m  · 2 brief (Slack: #ops, Web: example.org)
10:02–10:32     30m  Meeting: Weekly ops sync
10:32–10:40      8m  (away)
10:40–11:55   1h15m  Jira OPS-7 [OPS-7]
11:55–12:10     15m  Terminal: niriban [OPS-7]
`
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestEmptyDay(t *testing.T) {
	var b bytes.Buffer
	WriteToday(&b, Summarize(nil, 10*time.Minute), t0)
	if !strings.Contains(b.String(), "nothing recorded") {
		t.Errorf("got %q", b.String())
	}
}

func TestBriefNamesTopThreeByTime(t *testing.T) {
	var b bytes.Buffer
	WriteTimeline(&b, []attrib.Segment{
		seg(0, 1, "A", ""), seg(1, 2, "B", ""), seg(2, 3, "C", ""), seg(3, 4, "B", ""), seg(4, 5, "D", ""), seg(5, 6, "C", ""),
	}, 5*time.Minute)
	if want := "09:00–09:06      6m  · 6 brief (B, C, A)\n"; b.String() != want {
		t.Errorf("got %q, want %q", b.String(), want)
	}
}

func TestTodayShowsUsersOnlyWhenOthersAppear(t *testing.T) {
	ai := seg(0, 45, "Claude Code: infra (ai)", "")
	ai.User = "ai"
	var b bytes.Buffer
	WriteToday(&b, Summarize([]attrib.Segment{ai, seg(45, 60, "Terminal: niriban", "")}, 10*time.Minute), t0)
	if !strings.Contains(b.String(), "\nBy user\n    45m  ai\n    15m  you\n") {
		t.Errorf("missing users section:\n%s", b.String())
	}
	b.Reset()
	WriteToday(&b, Summarize(segs, 10*time.Minute), t0)
	if strings.Contains(b.String(), "By user") {
		t.Errorf("users section without other users:\n%s", b.String())
	}
}

func TestTimelineJSONKeepsEverySegment(t *testing.T) {
	var b bytes.Buffer
	low := seg(190, 191, "Browser", "")
	low.Confidence = attrib.Low
	low.User = "ai"
	low.Manual = true
	if err := WriteTimelineJSON(&b, append(segs, low)); err != nil {
		t.Fatal(err)
	}
	var got []TimelineSegment
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(segs)+1 || got[1].Label != "Slack: #ops" || got[1].Sec != 60 || !got[3].Meeting || got[4].Task != "OPS-7" {
		t.Fatalf("got %+v", got)
	}
	if last := got[len(got)-1]; last.Confidence != "low" || last.User != "ai" || !last.Manual || got[0].Manual || got[0].Confidence != "high" {
		t.Fatalf("got %+v", last)
	}
}

func TestTimelineJSONEmptyIsArray(t *testing.T) {
	var b bytes.Buffer
	WriteTimelineJSON(&b, nil)
	if strings.TrimSpace(b.String()) != "[]" {
		t.Fatalf("got %q", b.String())
	}
}

func TestPeopleTimeIsDropInsNotMeetings(t *testing.T) {
	s := Summarize([]attrib.Segment{
		seg(0, 20, PeopleLabel, ""),
		seg(20, 30, PeopleLabel+": Sam", ""),
		seg(30, 60, "Meeting", ""),
		seg(60, 70, "Drop-in notes", ""),
	}, 0)
	if s.People != 30*time.Minute || s.Meetings != 30*time.Minute {
		t.Fatalf("people %v meetings %v", s.People, s.Meetings)
	}
}
