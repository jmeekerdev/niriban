package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/live"
	"github.com/jmeekerdev/niriban/internal/nudge"
	"github.com/jmeekerdev/niriban/internal/report"
	"github.com/jmeekerdev/niriban/internal/store"
	"github.com/jmeekerdev/niriban/internal/tasks"
)

// Board is everything the board view draws; time spent comes separately, from the state stream.
type Board struct {
	Day     string         `json:"day"`
	Sources []tasks.Status `json:"sources"`
	Tasks   []Task         `json:"tasks"`
	Plan    []PlanItem     `json:"plan"`
	Issues  []tasks.Item   `json:"issues"` // open items from every source
	Notice  *Notice        `json:"notice,omitempty"`
}

// Notice reports what an action did outside niriban, such as a Jira transition.
type Notice struct {
	Text  string `json:"text"`
	Error bool   `json:"error,omitempty"`
}

type Task struct {
	ID     int64      `json:"id"`
	Key    string     `json:"key,omitempty"`
	Source string     `json:"source,omitempty"` // the source that owns Key, if any still does
	Title  string     `json:"title"`
	URL    string     `json:"url,omitempty"`
	Done   *time.Time `json:"done"`
}

type PlanItem struct {
	ID        int64 `json:"id"`
	Started   bool  `json:"started"`
	Deferrals int   `json:"deferrals"`
}

// Day is one day's timeline and totals for the day view.
type Day struct {
	Day      string                   `json:"day"`
	Segments []report.TimelineSegment `json:"segments"`
	live.Today
}

func (s *Server) today() (time.Time, string) {
	now := s.Now()
	mid := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return mid, mid.Format(time.DateOnly)
}

func (s *Server) getBoard(w http.ResponseWriter, r *http.Request) {
	s.replyBoard(w, r, r.URL.Query().Get("refresh") != "", nil)
}

// replyBoard sends the board, with an optional notice of what the last action did.
func (s *Server) replyBoard(w http.ResponseWriter, r *http.Request, refresh bool, n *Notice) {
	b, err := s.board(r.Context(), refresh)
	if err != nil {
		fail(w, err)
		return
	}
	b.Notice = n
	reply(w, b)
}

// board carries unfinished work into today, then gathers the board.
func (s *Server) board(ctx context.Context, refresh bool) (Board, error) {
	mid, day := s.today()
	if err := s.Store.CarryOver(ctx, day); err != nil {
		return Board{}, err
	}
	list, err := s.Store.Tasks(ctx, mid)
	if err != nil {
		return Board{}, err
	}
	plan, err := s.Store.Plan(ctx, day)
	if err != nil {
		return Board{}, err
	}
	b := Board{Day: day, Tasks: []Task{}, Plan: []PlanItem{}}
	if refresh {
		s.Tasks.Refresh()
	}
	b.Issues, b.Sources = s.Tasks.Mine()
	for _, t := range list {
		out := Task{ID: t.ID, Key: t.Key, Title: t.Title, Source: s.Tasks.SourceOf(t.Key), URL: s.Tasks.Browse(t.Key)}
		if !t.Done.IsZero() {
			out.Done = &t.Done
		}
		b.Tasks = append(b.Tasks, out)
	}
	for _, p := range plan {
		b.Plan = append(b.Plan, PlanItem{ID: p.TaskID, Started: !p.Started.IsZero(), Deferrals: p.Deferrals})
	}
	return b, nil
}

func (s *Server) addTask(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title string `json:"title"`
		Plan  bool   `json:"plan"`
	}
	if !decode(w, r, &in) {
		return
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		http.Error(w, "give a title", http.StatusBadRequest)
		return
	}
	t, err := s.Store.AddTask(r.Context(), "", title, s.Now())
	if err == nil && in.Plan {
		err = s.placeInPlan(r, t.ID, -1)
	}
	s.after(w, r, err)
}

// planTask puts a task (by id, or a ticket by key) into today's plan at pos; a negative pos appends.
func (s *Server) planTask(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    int64  `json:"id"`
		Key   string `json:"key"`
		Title string `json:"title"`
		Pos   int    `json:"pos"`
	}
	if !decode(w, r, &in) {
		return
	}
	id := in.ID
	if in.Key != "" {
		key := in.Key
		if !tasks.IsLocal(key) {
			key = strings.ToUpper(key)
		}
		t, err := s.Store.AddTask(r.Context(), key, cmpOr(strings.TrimSpace(in.Title), key), s.Now())
		if err != nil {
			fail(w, err)
			return
		}
		id = t.ID
	} else if _, err := s.Store.Task(r.Context(), id); err != nil {
		s.after(w, r, err)
		return
	}
	s.after(w, r, s.placeInPlan(r, id, in.Pos))
}

func (s *Server) placeInPlan(r *http.Request, id int64, pos int) error {
	_, day := s.today()
	ids, err := s.planIDs(r, day)
	if err != nil {
		return err
	}
	ids = slices.DeleteFunc(ids, func(x int64) bool { return x == id })
	if pos < 0 || pos > len(ids) {
		pos = len(ids)
	}
	return s.Store.SetPlan(r.Context(), day, slices.Insert(ids, pos, id))
}

func (s *Server) planIDs(r *http.Request, day string) ([]int64, error) {
	plan, err := s.Store.Plan(r.Context(), day)
	ids := make([]int64, 0, len(plan))
	for _, p := range plan {
		ids = append(ids, p.TaskID)
	}
	return ids, err
}

func (s *Server) unplanTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, day := s.today()
	ids, err := s.planIDs(r, day)
	if err == nil {
		err = s.Store.SetPlan(r.Context(), day, slices.DeleteFunc(ids, func(x int64) bool { return x == id }))
	}
	s.after(w, r, err)
}

// taskAction starts, finishes or reopens a task.
func (s *Server) taskAction(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	t, err := s.Store.Task(ctx, id)
	if err != nil {
		s.after(w, r, err)
		return
	}
	_, day := s.today()
	var n *Notice
	switch r.PathValue("action") {
	case "start":
		err = s.start(r, day, t)
	case "done":
		if err = s.Store.SetDone(ctx, id, s.Now()); err == nil {
			err = s.inPlan(r, day, id)
		}
		if err == nil && t.Done.IsZero() {
			n = s.finish(t.Key)
		}
	case "reopen":
		err = s.Store.Reopen(ctx, id)
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	s.replyBoard(w, r, false, n)
}

// finish marks a task done at the source that owns it; nil when there's nothing to do.
func (s *Server) finish(key string) *Notice {
	source, status, err := s.Tasks.Finish(key)
	switch {
	case source == "":
		return nil
	case err != nil:
		return &Notice{Text: key + " is still open in " + source + ": " + strings.TrimPrefix(err.Error(), "jira: "), Error: true}
	case tasks.IsLocal(key):
		return &Notice{Text: key + " checked off in " + source}
	}
	return &Notice{Text: key + " moved to " + status + " in " + source}
}

// start opens a ticket's workspace (its lane credits the time), or starts a timer on other tasks.
func (s *Server) start(r *http.Request, day string, t store.Task) error {
	if err := s.Store.Reopen(r.Context(), t.ID); err != nil {
		return err
	}
	if err := s.Store.Start(r.Context(), day, t.ID, s.Now()); err != nil {
		return err
	}
	if t.Key != "" && !tasks.IsLocal(t.Key) {
		s.Open(t.Key, "")
		return nil
	}
	return s.Emit(event.Wire{Source: "manual", Kind: "start", Data: map[string]any{"label": t.Title, "task": t.Key, "meeting": false}})
}

// inPlan appends a task to the day's plan unless it is already there.
func (s *Server) inPlan(r *http.Request, day string, id int64) error {
	ids, err := s.planIDs(r, day)
	if err != nil || slices.Contains(ids, id) {
		return err
	}
	return s.Store.SetPlan(r.Context(), day, append(ids, id))
}

func (s *Server) dropTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, day := s.today()
	ids, err := s.planIDs(r, day)
	if err == nil {
		err = s.Store.SetPlan(r.Context(), day, slices.DeleteFunc(ids, func(x int64) bool { return x == id }))
	}
	if err == nil {
		err = s.Store.DropTask(r.Context(), id, s.Now())
	}
	s.after(w, r, err)
}

func (s *Server) getDay(w http.ResponseWriter, r *http.Request) {
	from, to, err := live.DayRange(r.URL.Query().Get("date"), s.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	segs, err := live.Day(r.Context(), s.Store, from, to, s.Opt)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, Day{Day: from.Format(time.DateOnly), Segments: report.Timeline(segs),
		Today: live.Totals(report.Summarize(segs, s.MinReport))})
}

func (s *Server) getWeek(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if _, err := live.WeekDays(date, s.Now()); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	wk, err := live.LoadWeek(r.Context(), s.Store, date, s.Now(), s.Opt, s.MinReport)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, wk)
}

// addEntry credits a past span by hand, as `niriban track add` does.
func (s *Server) addEntry(w http.ResponseWriter, r *http.Request) {
	var in struct {
		From, To, Label, Task string
		Meeting, Ignore       bool
	}
	if !decode(w, r, &in) {
		return
	}
	from, err1 := time.Parse(time.RFC3339, in.From)
	to, err2 := time.Parse(time.RFC3339, in.To)
	label, task := strings.TrimSpace(in.Label), strings.ToUpper(strings.TrimSpace(in.Task))
	var bad string
	switch {
	case err1 != nil || err2 != nil:
		bad = "from and to must be RFC 3339 times"
	case !to.After(from):
		bad = "to must be after from"
	case label == "" && task == "" && !in.Ignore:
		bad = "give a label, a task or ignore"
	}
	if bad != "" {
		http.Error(w, bad, http.StatusBadRequest)
		return
	}
	err := s.Emit(event.Wire{Source: "manual", Kind: "entry", Data: map[string]any{
		"label": label, "task": task, "meeting": in.Meeting, "ignore": in.Ignore,
		"from_ms": from.UnixMilli(), "to_ms": to.UnixMilli()}})
	done(w, err)
}

// answerPrompt records the answer to a prompt from the state stream, as `niriban nudge answer` does.
func (s *Server) answerPrompt(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID, Choice, Note string
		Min              int
	}
	if !decode(w, r, &in) {
		return
	}
	ws, err := nudge.Answer(in.ID, in.Choice, nudge.Reply{Note: in.Note, Min: in.Min}, s.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	for _, e := range ws {
		if err := s.Emit(e); err != nil {
			fail(w, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// startTimer starts a timer, as `niriban track start` does.
func (s *Server) startTimer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Label, Task string
		Meeting     bool
	}
	if !decode(w, r, &in) {
		return
	}
	label, task := strings.TrimSpace(in.Label), strings.ToUpper(strings.TrimSpace(in.Task))
	if label == "" && task == "" {
		http.Error(w, "give a label or a task", http.StatusBadRequest)
		return
	}
	done(w, s.Emit(event.Wire{Source: "manual", Kind: "start", Data: map[string]any{"label": label, "task": task, "meeting": in.Meeting}}))
}

func (s *Server) stopTimer(w http.ResponseWriter, r *http.Request) {
	done(w, s.Emit(event.Wire{Source: "manual", Kind: "stop"}))
}

// streamState relays the daemon's state stream as server-sent events.
func (s *Server) streamState(w http.ResponseWriter, r *http.Request) {
	lines, stop, ok := s.Hub.Subscribe()
	if !ok {
		http.Error(w, "too many listeners", http.StatusServiceUnavailable)
		return
	}
	defer stop()
	flush := func() {
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ping.C:
			fmt.Fprint(w, ": ping\n\n")
		case line, open := <-lines:
			if !open {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", strings.TrimSpace(string(line)))
		}
		flush()
	}
}

// after replies with the fresh board, or the error.
func (s *Server) after(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		fail(w, err)
		return
	}
	s.replyBoard(w, r, false, nil)
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
	}
	return id, err == nil
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(v); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return false
	}
	return true
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func done(w http.ResponseWriter, err error) {
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNoTask) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
