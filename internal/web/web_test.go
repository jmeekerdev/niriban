package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/attrib"
	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/live"
	"github.com/jmeekerdev/niriban/internal/store"
	"github.com/jmeekerdev/niriban/internal/tasks"
)

const addr = "127.0.0.1:47321"

type fakeJira struct {
	issues    []tasks.Item
	err       error
	calls     int
	finished  []string
	finishErr error
	finishes  bool
}

func (f *fakeJira) Name() string                { return "Jira" }
func (f *fakeJira) Mine() ([]tasks.Item, error) { f.calls++; return f.issues, f.err }
func (f *fakeJira) Owns(key string) bool        { return !tasks.IsLocal(key) }
func (f *fakeJira) Finishes() bool              { return f.finishes }
func (f *fakeJira) Browse(key string) string    { return "https://jira.test/browse/" + key }
func (f *fakeJira) Finish(key string) (string, error) {
	f.finished = append(f.finished, key)
	return "Done", f.finishErr
}

type rig struct {
	srv    *Server
	h      http.Handler
	jira   *fakeJira
	opened []string
	sent   []event.Wire
	now    time.Time
}

func newRig(t *testing.T) *rig {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	opt, err := attrib.NewOptions(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{jira: &fakeJira{issues: []tasks.Item{{Key: "OPS-1", Summary: "Fix it", Status: "To Do"}}, finishes: true},
		now: time.Date(2027, 1, 4, 10, 0, 0, 0, time.Local)}
	r.srv = &Server{Store: st, Hub: live.NewHub(), Opt: opt, Token: "secret", Addr: addr,
		Tasks: tasks.Sources{tasks.Cache(r.jira, 2*time.Minute, func() time.Time { return r.now })},
		Now:   func() time.Time { return r.now },
		Open:  func(key, tpl string) { r.opened = append(r.opened, strings.TrimSpace(key+" "+tpl)) },
		Emit:  func(w event.Wire) error { r.sent = append(r.sent, w); return nil }}
	r.h = r.srv.Handler()
	return r
}

// do sends an authenticated same-origin request and decodes a JSON reply into out.
func (r *rig) do(t *testing.T, method, path, body string, out any) int {
	t.Helper()
	req := httptest.NewRequest(method, "http://"+addr+path, strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "secret"})
	if method != "GET" {
		req.Header.Set("Origin", "http://"+addr)
	}
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	if out != nil && w.Code < 300 {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatalf("%s %s: %v in %s", method, path, err, w.Body)
		}
	}
	return w.Code
}

func TestLoginSetsCookieAndRedirects(t *testing.T) {
	r := newRig(t)
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, httptest.NewRequest("GET", "http://"+addr+"/login?t=secret", nil))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("login: %d %v", w.Code, w.Header())
	}
	c := w.Result().Cookies()
	if len(c) != 1 || c[0].Value != "secret" || !c[0].HttpOnly || c[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie: %+v", c)
	}
	w = httptest.NewRecorder()
	r.h.ServeHTTP(w, httptest.NewRequest("GET", "http://"+addr+"/login?t=wrong", nil))
	if w.Code != http.StatusUnauthorized || len(w.Result().Cookies()) != 0 {
		t.Fatalf("bad token: %d", w.Code)
	}
}

func TestGuardRefusesStrangers(t *testing.T) {
	r := newRig(t)
	cases := []struct {
		name string
		req  func() *http.Request
		want int
	}{
		{"no cookie", func() *http.Request { return httptest.NewRequest("GET", "http://"+addr+"/api/board", nil) }, 401},
		{"rebound host", func() *http.Request {
			q := httptest.NewRequest("GET", "http://evil.test/api/board", nil)
			q.AddCookie(&http.Cookie{Name: cookieName, Value: "secret"})
			return q
		}, 403},
		{"cross-site post", func() *http.Request {
			q := httptest.NewRequest("POST", "http://"+addr+"/api/tasks", strings.NewReader(`{"title":"x"}`))
			q.AddCookie(&http.Cookie{Name: cookieName, Value: "secret"})
			q.Header.Set("Origin", "http://evil.test")
			return q
		}, 403},
		{"post without origin", func() *http.Request {
			q := httptest.NewRequest("POST", "http://"+addr+"/api/tasks", strings.NewReader(`{"title":"x"}`))
			q.AddCookie(&http.Cookie{Name: cookieName, Value: "secret"})
			return q
		}, 403},
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		r.h.ServeHTTP(w, c.req())
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", c.name, w.Code, c.want)
		}
	}
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, httptest.NewRequest("GET", "http://localhost:47321/manifest.webmanifest", nil))
	if w.Code != 200 {
		t.Errorf("manifest needs no cookie: %d", w.Code)
	}
}

func TestBoardListsJiraAndCachesIt(t *testing.T) {
	r := newRig(t)
	var b Board
	if code := r.do(t, "GET", "/api/board", "", &b); code != 200 {
		t.Fatalf("board: %d", code)
	}
	if b.Day != "2027-01-04" || len(b.Sources) != 1 || !b.Sources[0].Finish || len(b.Issues) != 1 || b.Issues[0].URL == "" || b.Issues[0].Source != "Jira" {
		t.Fatalf("board: %+v", b)
	}
	r.do(t, "GET", "/api/board", "", &b)
	if r.jira.calls != 1 {
		t.Fatalf("jira asked %d times", r.jira.calls)
	}
	r.do(t, "GET", "/api/board?refresh=1", "", &b)
	if r.jira.calls != 2 {
		t.Fatalf("refresh ignored: %d calls", r.jira.calls)
	}
	r.jira.err = errors.New("jira: 401 nope")
	r.do(t, "GET", "/api/board?refresh=1", "", &b)
	if b.Sources[0].Error != "jira: 401 nope" || len(b.Issues) != 1 {
		t.Fatalf("a failed refresh keeps the last list: %+v", b)
	}
}

func TestPlanTicketThenStartOpensWorkspace(t *testing.T) {
	r := newRig(t)
	var b Board
	r.do(t, "POST", "/api/tasks", `{"title":"Write notes"}`, &b)
	if code := r.do(t, "POST", "/api/plan", `{"key":"OPS-1","title":"Fix it","pos":0}`, &b); code != 200 {
		t.Fatalf("plan: %d", code)
	}
	if len(b.Tasks) != 2 || len(b.Plan) != 1 || b.Tasks[1].Key != "OPS-1" || b.Plan[0].ID != b.Tasks[1].ID {
		t.Fatalf("board: %+v", b)
	}
	note := b.Tasks[0].ID
	r.do(t, "POST", "/api/plan", `{"id":`+itoa(note)+`,"pos":0}`, &b)
	if b.Plan[0].ID != note {
		t.Fatalf("pos 0 goes first: %+v", b.Plan)
	}
	r.do(t, "POST", "/api/tasks/"+itoa(b.Plan[1].ID)+"/start", "", &b)
	if len(r.opened) != 1 || r.opened[0] != "OPS-1" || !b.Plan[1].Started || len(r.sent) != 0 {
		t.Fatalf("start ticket: opened %v sent %v plan %+v", r.opened, r.sent, b.Plan)
	}
	r.do(t, "POST", "/api/tasks/"+itoa(note)+"/start", "", &b)
	if len(r.sent) != 1 || r.sent[0].Kind != "start" || r.sent[0].Data["label"] != "Write notes" {
		t.Fatalf("start ad-hoc: %+v", r.sent)
	}
}

func TestDoneReopenDropAndUnplan(t *testing.T) {
	r := newRig(t)
	var b Board
	r.do(t, "POST", "/api/tasks", `{"title":"a","plan":true}`, &b)
	id := itoa(b.Tasks[0].ID)
	r.do(t, "POST", "/api/tasks/"+id+"/done", "", &b)
	if b.Tasks[0].Done == nil {
		t.Fatalf("done: %+v", b.Tasks[0])
	}
	r.do(t, "POST", "/api/tasks/"+id+"/reopen", "", &b)
	if b.Tasks[0].Done != nil {
		t.Fatalf("reopen: %+v", b.Tasks[0])
	}
	r.do(t, "DELETE", "/api/plan/"+id, "", &b)
	if len(b.Plan) != 0 || len(b.Tasks) != 1 {
		t.Fatalf("unplan: %+v", b)
	}
	r.do(t, "DELETE", "/api/tasks/"+id, "", &b)
	if len(b.Tasks) != 0 {
		t.Fatalf("drop: %+v", b)
	}
	if code := r.do(t, "POST", "/api/tasks/999/done", "", nil); code != 404 {
		t.Fatalf("missing task: %d", code)
	}
	if code := r.do(t, "POST", "/api/tasks", `{"title":"  "}`, nil); code != 400 {
		t.Fatalf("blank title: %d", code)
	}
}

func TestBoardCarriesOverYesterday(t *testing.T) {
	r := newRig(t)
	var b Board
	r.now = r.now.AddDate(0, 0, -1)
	r.do(t, "POST", "/api/tasks", `{"title":"a","plan":true}`, &b)
	r.now = r.now.AddDate(0, 0, 1)
	r.do(t, "GET", "/api/board", "", &b)
	if len(b.Plan) != 1 || b.Plan[0].Deferrals != 1 {
		t.Fatalf("carry-over: %+v", b.Plan)
	}
}

func TestEntryAndTimerStopEmitManualEvents(t *testing.T) {
	r := newRig(t)
	body := `{"from":"2027-01-04T09:00:00+00:00","to":"2027-01-04T09:30:00+00:00","label":"Standup","meeting":true}`
	if code := r.do(t, "POST", "/api/entries", body, nil); code != 204 {
		t.Fatalf("entry: %d", code)
	}
	w := r.sent[0]
	if w.Source != "manual" || w.Kind != "entry" || w.Data["label"] != "Standup" || w.Data["meeting"] != true ||
		w.Data["to_ms"].(int64)-w.Data["from_ms"].(int64) != 30*60*1000 {
		t.Fatalf("entry wire: %+v", w)
	}
	for _, bad := range []string{
		`{"from":"2027-01-04T09:30:00Z","to":"2027-01-04T09:00:00Z","label":"x"}`,
		`{"from":"2027-01-04T09:00:00Z","to":"2027-01-04T09:30:00Z"}`,
		`{"from":"soon","to":"2027-01-04T09:30:00Z","label":"x"}`,
	} {
		if code := r.do(t, "POST", "/api/entries", bad, nil); code != 400 {
			t.Errorf("%s: %d", bad, code)
		}
	}
	r.do(t, "POST", "/api/timer/stop", "", nil)
	if r.sent[len(r.sent)-1].Kind != "stop" {
		t.Fatalf("stop: %+v", r.sent)
	}
}

func TestDayReturnsSegmentsAndTotals(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	at := r.now.Add(-time.Hour)
	r.srv.Store.Insert(ctx, event.Event{TS: at, Source: "manual", Kind: "entry", UID: 1,
		Data: map[string]any{"from_ms": at.UnixMilli(), "to_ms": at.Add(20 * time.Minute).UnixMilli(), "label": "Planning", "task": "OPS-1"}})
	var d Day
	if code := r.do(t, "GET", "/api/day?date=2027-01-04", "", &d); code != 200 {
		t.Fatalf("day: %d", code)
	}
	if d.Day != "2027-01-04" || len(d.Segments) == 0 || d.Tasks[0].Name != "OPS-1" || d.TrackedSec != 1200 {
		t.Fatalf("day: %+v", d)
	}
	if code := r.do(t, "GET", "/api/day?date=2099-01-01", "", nil); code != 400 {
		t.Fatalf("future day: %d", code)
	}
}

func TestWeekTotalsEachDay(t *testing.T) {
	r := newRig(t)
	at := r.now.Add(-time.Hour)
	r.srv.Store.Insert(context.Background(), event.Event{TS: at, Source: "manual", Kind: "entry", UID: 1,
		Data: map[string]any{"from_ms": at.UnixMilli(), "to_ms": at.Add(20 * time.Minute).UnixMilli(), "label": "Planning", "task": "OPS-1"}})
	var w live.Week
	if code := r.do(t, "GET", "/api/week?date=2027-01-04", "", &w); code != 200 {
		t.Fatalf("week: %d", code)
	}
	if w.From != "2027-01-04" || len(w.Days) != 1 || w.Days[0].TrackedSec != 1200 || w.FocusSec != 1200 {
		t.Fatalf("week: %+v", w)
	}
	if code := r.do(t, "GET", "/api/week?date=2099-01-01", "", nil); code != 400 {
		t.Fatalf("future week: %d", code)
	}
}

func TestStateStreamsServerSentEvents(t *testing.T) {
	r := newRig(t)
	r.srv.Hub.Publish(live.State{Day: "2027-01-04"})
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest("GET", "http://"+addr+"/api/state", nil).WithContext(ctx)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "secret"})
	pr, pw := io.Pipe()
	w := &streamRecorder{ResponseRecorder: httptest.NewRecorder(), w: pw}
	go func() { r.h.ServeHTTP(w, req); pw.Close() }()
	buf := make([]byte, 256)
	n, _ := pr.Read(buf)
	cancel()
	if got := string(buf[:n]); !strings.HasPrefix(got, "data: {") || !strings.Contains(got, `"day":"2027-01-04"`) {
		t.Fatalf("sse: %q", got)
	}
}

type streamRecorder struct {
	*httptest.ResponseRecorder
	w io.Writer
}

func (s *streamRecorder) Write(b []byte) (int, error) { return s.w.Write(b) }
func (s *streamRecorder) Flush()                      {}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }

func TestDoneTicketMovesItToDoneInJira(t *testing.T) {
	r := newRig(t)
	var b Board
	r.do(t, "POST", "/api/plan", `{"key":"OPS-1","title":"Fix it","pos":0}`, &b)
	r.do(t, "POST", "/api/tasks", `{"title":"notes"}`, &b)
	ticket, note := itoa(b.Tasks[0].ID), itoa(b.Tasks[1].ID)
	r.do(t, "POST", "/api/tasks/"+ticket+"/done", "", &b)
	if len(r.jira.finished) != 1 || r.jira.finished[0] != "OPS-1" || b.Tasks[0].Done == nil {
		t.Fatalf("finished %v tasks %+v", r.jira.finished, b.Tasks)
	}
	if len(b.Issues) != 0 || b.Notice == nil || b.Notice.Error || !strings.Contains(b.Notice.Text, "OPS-1") {
		t.Fatalf("issue stays listed or no notice: %+v %+v", b.Issues, b.Notice)
	}
	r.do(t, "POST", "/api/tasks/"+ticket+"/done", "", &b)
	r.do(t, "POST", "/api/tasks/"+ticket+"/reopen", "", &b)
	b = Board{}
	r.do(t, "POST", "/api/tasks/"+note+"/done", "", &b)
	if len(r.jira.finished) != 1 || b.Notice != nil {
		t.Fatalf("only a ticket's first done goes to Jira: %v %+v", r.jira.finished, b.Notice)
	}
}

func TestDoneTicketKeepsLocalDoneWhenJiraFails(t *testing.T) {
	r := newRig(t)
	r.jira.finishErr = errors.New("jira: OPS-1 has no transition to Done from here")
	var b Board
	r.do(t, "POST", "/api/plan", `{"key":"OPS-1","title":"Fix it","pos":0}`, &b)
	if code := r.do(t, "POST", "/api/tasks/"+itoa(b.Tasks[0].ID)+"/done", "", &b); code != 200 {
		t.Fatalf("done: %d", code)
	}
	if b.Tasks[0].Done == nil || len(b.Issues) != 1 || b.Notice == nil || !b.Notice.Error || !strings.Contains(b.Notice.Text, "no transition") {
		t.Fatalf("board %+v notice %+v", b, b.Notice)
	}
}

func TestDoneStaysLocalWhenFinishingIsOff(t *testing.T) {
	r := newRig(t)
	r.jira.finishes = false
	var b Board
	r.do(t, "POST", "/api/plan", `{"key":"OPS-1","title":"Fix it","pos":0}`, &b)
	r.do(t, "POST", "/api/tasks/"+itoa(b.Tasks[0].ID)+"/done", "", &b)
	if len(r.jira.finished) != 0 || b.Notice != nil || b.Tasks[0].Done == nil {
		t.Fatalf("finished %v notice %+v", r.jira.finished, b.Notice)
	}
}

func TestBoardWithoutSourcesListsNothing(t *testing.T) {
	r := newRig(t)
	r.srv.Tasks = nil
	var b Board
	r.do(t, "GET", "/api/board", "", &b)
	if b.Sources == nil || len(b.Sources) != 0 || b.Issues == nil || len(b.Issues) != 0 {
		t.Fatalf("board %+v", b)
	}
}

func TestLocalItemStartsATimerAndDoneChecksItOff(t *testing.T) {
	r := newRig(t)
	path := filepath.Join(t.TempDir(), "todo.md")
	os.WriteFile(path, []byte("# Home\n- [ ] Fix the gutter\n"), 0o600)
	r.srv.Tasks = append(tasks.Sources{tasks.NewFile(path, true, nil)}, r.srv.Tasks...)
	var b Board
	r.do(t, "GET", "/api/board", "", &b)
	if len(b.Issues) != 2 || b.Issues[0].Key != "#fix-the-gutter" || b.Issues[0].Source != "todo.md" || b.Issues[0].URL != "" {
		t.Fatalf("issues %+v", b.Issues)
	}
	r.do(t, "POST", "/api/plan", `{"key":"#fix-the-gutter","title":"Fix the gutter","pos":0}`, &b)
	id := itoa(b.Tasks[0].ID)
	if b.Tasks[0].Key != "#fix-the-gutter" || b.Tasks[0].Source != "todo.md" {
		t.Fatalf("task %+v", b.Tasks[0])
	}
	r.do(t, "POST", "/api/tasks/"+id+"/start", "", &b)
	if len(r.opened) != 0 || len(r.sent) != 1 || r.sent[0].Data["task"] != "#fix-the-gutter" || r.sent[0].Data["label"] != "Fix the gutter" {
		t.Fatalf("opened %v sent %+v", r.opened, r.sent)
	}
	r.do(t, "POST", "/api/tasks/"+id+"/done", "", &b)
	if got, _ := os.ReadFile(path); string(got) != "# Home\n- [x] Fix the gutter\n" || b.Notice == nil || b.Notice.Text != "#fix-the-gutter checked off in todo.md" {
		t.Fatalf("file %q notice %+v", got, b.Notice)
	}
	if len(r.jira.finished) != 0 || len(b.Issues) != 1 {
		t.Fatalf("finished %v issues %+v", r.jira.finished, b.Issues)
	}
}

func TestAnswerAPromptEmitsItsEvents(t *testing.T) {
	r := newRig(t)
	if code := r.do(t, "POST", "/api/prompts", `{"id":"away:1000-61000","choice":"meeting","note":"design"}`, nil); code != 204 {
		t.Fatalf("answer: %d", code)
	}
	if len(r.sent) != 2 || r.sent[0].Data["label"] != "Meeting: design" || r.sent[1].Kind != "dismiss" {
		t.Fatalf("sent %+v", r.sent)
	}
	if code := r.do(t, "POST", "/api/prompts", `{"id":"eod:2027-01-04","choice":"people"}`, nil); code != 400 {
		t.Fatalf("bad choice: %d", code)
	}
}
