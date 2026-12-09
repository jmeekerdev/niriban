package ingest

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

func newIngester(t *testing.T) (*Ingester, chan event.Event) {
	t.Helper()
	r, err := event.NewRedactor(nil)
	if err != nil {
		t.Fatal(err)
	}
	ch := make(chan event.Event, 16)
	return New(r, ch, slog.New(slog.NewTextHandler(io.Discard, nil))), ch
}

func recv(t *testing.T, ch chan event.Event) event.Event {
	t.Helper()
	select {
	case e := <-ch:
		return e
	case <-time.After(2 * time.Second):
		t.Fatal("no event received")
	}
	return event.Event{}
}

func TestAcceptEnforcesPolicyAndRedacts(t *testing.T) {
	in, ch := newIngester(t)
	if err := in.Accept(SharedPolicy, event.Wire{Source: "browser", Kind: "focus"}, 1001); err == nil {
		t.Fatal("shared socket accepted a browser event")
	}
	if err := in.Accept(SharedPolicy, event.Wire{Source: "shell", Kind: "start",
		Data: map[string]any{"cmd": "export TOKEN=abc"}}, 1001); err != nil {
		t.Fatal(err)
	}
	e := recv(t, ch)
	if e.UID != 1001 || e.Data["cmd"] != "export TOKEN=[REDACTED]" {
		t.Fatalf("event: %+v", e)
	}
	if rej, _ := in.Stats(); rej != 1 {
		t.Fatalf("rejected=%d", rej)
	}
}

func TestAcceptDropsWhenQueueFull(t *testing.T) {
	r, _ := event.NewRedactor(nil)
	in := New(r, make(chan event.Event), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := in.Accept(UserPolicy, event.Wire{Source: "idle", Kind: "end"}, 1); err != ErrQueueFull {
		t.Fatalf("err=%v", err)
	}
}

func TestUnixSocketStampsPeerUIDAndSkipsBadLines(t *testing.T) {
	in, ch := newIngester(t)
	path := filepath.Join(t.TempDir(), "rt", "ingest.sock")
	ln, err := Listen(SocketSpec{Path: path, Mode: 0o600, DirMode: 0o700})
	if err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(path)
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("socket mode %v", st.Mode().Perm())
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go in.ServeUnix(ctx, ln, UserPolicy)

	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(c, "not json\n{\"source\":\"idle\",\"kind\":\"start\",\"data\":{\"since_sec\":120}}\n")
	c.Close()
	e := recv(t, ch)
	if e.UID != os.Getuid() || e.Kind != "start" || e.Data["since_sec"] != int64(120) {
		t.Fatalf("event: %+v", e)
	}
}

func TestListenRefusesLiveSocketAndReplacesStale(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.sock")
	ln, err := Listen(SocketSpec{Path: path, Mode: 0o600})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Listen(SocketSpec{Path: path, Mode: 0o600}); err == nil {
		t.Fatal("second listener on a live socket succeeded")
	}
	ln.SetUnlinkOnClose(false)
	ln.Close()
	ln2, err := Listen(SocketSpec{Path: path, Mode: 0o600})
	if err != nil {
		t.Fatalf("stale socket not replaced: %v", err)
	}
	ln2.Close()
}

func TestHTTPAuthOriginAndBatch(t *testing.T) {
	in, ch := newIngester(t)
	srv := httptest.NewServer(in.HTTPHandler(strings.Repeat("t", 64), 1000))
	defer srv.Close()

	do := func(auth, origin, body string) int {
		req, _ := http.NewRequest("POST", srv.URL+"/v1/events", strings.NewReader(body))
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	body := `{"events":[{"source":"browser","kind":"tab","data":{"url":"https://x.com/a?q=1","tab_id":3}},{"source":"shell","kind":"start"}]}`
	good := strings.Repeat("t", 64)
	if code := do("wrong", "", body); code != 401 {
		t.Fatalf("bad token: %d", code)
	}
	if code := do(good, "https://evil.example", body); code != 403 {
		t.Fatalf("web origin: %d", code)
	}
	if code := do(good, "chrome-extension://abc", body); code != 200 {
		t.Fatalf("good request: %d", code)
	}
	e := recv(t, ch)
	if e.Data["url"] != "https://x.com/a" || e.UID != 1000 {
		t.Fatalf("event: %+v", e)
	}
	select {
	case e := <-ch:
		t.Fatalf("shell event accepted over HTTP: %+v", e)
	default:
	}
}

func TestManualIsUserSocketOnly(t *testing.T) {
	in, ch := newIngester(t)
	w := event.Wire{Source: "manual", Kind: "stop"}
	if err := in.Accept(SharedPolicy, w, 1001); err == nil {
		t.Fatal("shared socket accepted a manual event")
	}
	if err := in.Accept(UserPolicy, w, 1000); err != nil {
		t.Fatal(err)
	}
	recv(t, ch)
}
