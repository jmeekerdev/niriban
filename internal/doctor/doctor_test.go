package doctor

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/store"
)

func TestDoctorReportsMissingPiecesAndLastSeen(t *testing.T) {
	root := t.TempDir()
	paths := config.Paths{ConfigDir: root, DataDir: root, RuntimeDir: root, SharedDir: filepath.Join(root, "nope")}
	now := time.Now()
	st, err := store.Open(paths.DBFile())
	if err != nil {
		t.Fatal(err)
	}
	st.Insert(context.Background(), event.Event{TS: now.Add(-time.Minute), Source: "shell", Kind: "start", UID: 1001})
	st.Close()

	cfg := config.Default()
	cfg.HTTPAddr = "127.0.0.1:1"
	cfg.SwayidleCommand = []string{"definitely-not-installed-swayidle"}
	res := Run(context.Background(), Env{Paths: paths, Config: cfg, WaylandSocket: filepath.Join(root, "no-wayland"),
		LogindAddress: "unix:path=" + filepath.Join(root, "no-bus"), Now: now})
	byName := map[string][]Result{}
	for _, r := range res {
		byName[r.Name] = append(byName[r.Name], r)
	}
	if byName["idle"][0].Level != Fail {
		t.Fatalf("idle with no compositor and no swayidle: %+v", byName["idle"])
	}
	if byName["logind"][0].Level != Warn {
		t.Fatalf("logind with no bus: %+v", byName["logind"])
	}
	if byName["niri"][0].Level != Fail || byName["daemon"][0].Level != Fail || byName["shared socket"][0].Level != Warn {
		t.Fatalf("results: %+v", res)
	}
	var shell, browser bool
	for _, r := range byName["last seen"] {
		shell = shell || (strings.HasPrefix(r.Detail, "shell") && r.Level == OK && strings.Contains(r.Detail, "1001"))
		browser = browser || (strings.HasPrefix(r.Detail, "browser") && strings.Contains(r.Detail, "never"))
	}
	if !shell || !browser {
		t.Fatalf("last seen: %+v", byName["last seen"])
	}
}
