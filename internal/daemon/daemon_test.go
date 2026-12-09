package daemon

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/emit"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/live"
	"github.com/jmeekerdev/niriban/internal/store"
)

func TestDaemonRecordsEmittedEventsEndToEnd(t *testing.T) {
	root := t.TempDir()
	paths := config.Paths{
		ConfigDir:  filepath.Join(root, "cfg"),
		DataDir:    filepath.Join(root, "data"),
		RuntimeDir: filepath.Join(root, "run"),
		SharedDir:  filepath.Join(root, "missing-shared"),
	}
	cfg := config.Default()
	cfg.IdleSource = "none"
	d := &Daemon{Paths: paths, Config: cfg, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), DisableHTTP: true,
		LogindAddress: "unix:path=" + filepath.Join(t.TempDir(), "no-bus")}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- d.Run(ctx) }()

	sock := paths.UserSocket()
	deadline := time.Now().Add(3 * time.Second)
	var err error
	for time.Now().Before(deadline) {
		if err = emit.Send([]string{sock}, emit.IdleEvent("start", 120)); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("daemon never accepted: %v", err)
	}
	emit.Send([]string{sock}, event.Wire{Source: "niri", Kind: "focus"}) // must be rejected: not ingestable

	conn, err := net.Dial("unix", paths.StateSocket())
	if err != nil {
		t.Fatalf("state socket: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var state live.State
	if err := json.NewDecoder(conn).Decode(&state); err != nil {
		t.Fatalf("state line: %v", err)
	}
	conn.Close()
	if state.Day != time.Now().Format(time.DateOnly) {
		t.Fatalf("state day %q", state.Day)
	}

	time.Sleep(2 * batchDelay)
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}

	st, err := store.Open(paths.DBFile())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	evs, _ := st.Events(context.Background(), time.Now().Add(-time.Minute), time.Now().Add(time.Minute))
	var kinds []string
	for _, e := range evs {
		kinds = append(kinds, e.Source+"/"+e.Kind)
	}
	want := []string{"daemon/start", "idle/start", "daemon/stop"}
	if len(kinds) != len(want) {
		t.Fatalf("events %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("events %v, want %v", kinds, want)
		}
	}
}

func TestSplitHTTPSendsV1ToTheExtension(t *testing.T) {
	tag := func(s string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, s) })
	}
	h := splitHTTP(tag("ext"), tag("ui"))
	for path, want := range map[string]string{"/v1/ping": "ext", "/": "ui", "/api/board": "ui", "/v1": "ui"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Body.String() != want {
			t.Errorf("%s went to %s, want %s", path, w.Body, want)
		}
	}
}
