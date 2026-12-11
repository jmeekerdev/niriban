package doctor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/store"
	"github.com/jmeekerdev/niriban/internal/wm"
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
	res := Run(context.Background(), Env{Paths: paths, Config: cfg, CompositorErr: errors.New("no supported compositor found"), WaylandSocket: filepath.Join(root, "no-wayland"),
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
	if byName["compositor"][0].Level != Fail || byName["daemon"][0].Level != Fail || byName["shared socket"][0].Level != Warn {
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

func TestDoctorChecksJiraTokenOnlyWhenConfigured(t *testing.T) {
	cfg := config.Default()
	var got []Result
	add := func(l Level, name, format string, args ...any) {
		got = append(got, Result{l, name, fmt.Sprintf(format, args...)})
	}
	checkJira(Env{Config: cfg}, add)
	if len(got) != 0 {
		t.Fatalf("unconfigured: %+v", got)
	}
	cfg.Jira.URL, cfg.Jira.Email, cfg.Jira.TokenFile = "https://acme.atlassian.net", "me@acme.test", filepath.Join(t.TempDir(), "missing")
	checkJira(Env{Config: cfg}, add)
	if len(got) != 1 || got[0].Level != Fail {
		t.Fatalf("missing token: %+v", got)
	}
}

func TestDoctorWarnsAboutUnreadableTemplates(t *testing.T) {
	var got []Result
	add := func(l Level, name, format string, args ...any) {
		got = append(got, Result{l, name, fmt.Sprintf(format, args...)})
	}
	paths := config.Paths{ConfigDir: t.TempDir()}
	checkTemplates(Env{Paths: paths}, add)
	if len(got) != 0 {
		t.Fatalf("no templates: %+v", got)
	}
	config.SaveTemplate(paths.TemplatesDir(), config.Template{ID: "ok", Name: "OK", Launch: [][]string{{"foot"}}})
	os.WriteFile(filepath.Join(paths.TemplatesDir(), "bad.toml"), []byte("launch = 1\n"), 0o600)
	checkTemplates(Env{Paths: paths}, add)
	if len(got) != 1 || got[0].Level != Warn || !strings.Contains(got[0].Detail, "bad.toml") {
		t.Fatalf("bad template: %+v", got)
	}
}

func TestDoctorWarnsAboutABadRemindersFile(t *testing.T) {
	var got []Result
	add := func(l Level, name, format string, args ...any) {
		got = append(got, Result{l, name, fmt.Sprintf(format, args...)})
	}
	paths := config.Paths{ConfigDir: t.TempDir()}
	checkReminders(Env{Paths: paths}, add)
	if len(got) != 0 {
		t.Fatalf("no file: %+v", got)
	}
	os.WriteFile(paths.RemindersFile(), []byte("daily_goal_hours = 0\n"), 0o600)
	checkReminders(Env{Paths: paths}, add)
	if len(got) != 1 || got[0].Level != Warn || !strings.Contains(got[0].Detail, "daily_goal_hours") {
		t.Fatalf("bad file: %+v", got)
	}
}

type fakeCompositor struct {
	wm.Compositor
	version string
	err     error
}

func (f fakeCompositor) Name() string                            { return "sway" }
func (f fakeCompositor) Version(context.Context) (string, error) { return f.version, f.err }

func TestDoctorNamesTheCompositor(t *testing.T) {
	cases := []struct {
		env   Env
		level Level
		want  string
	}{
		{Env{Compositor: fakeCompositor{version: "1.10.1"}}, OK, "sway 1.10.1"},
		{Env{Compositor: fakeCompositor{err: errors.New("refused")}}, Fail, "cannot query sway: refused"},
		{Env{CompositorErr: errors.New("SWAYSOCK is not set")}, Fail, "SWAYSOCK is not set"},
		{Env{Config: config.Config{Compositor: "none"}}, Warn, "disabled (compositor = none)"},
	}
	for _, c := range cases {
		var got []Result
		checkCompositor(context.Background(), c.env, func(l Level, name, format string, args ...any) {
			got = append(got, Result{l, name, fmt.Sprintf(format, args...)})
		})
		if len(got) != 1 || got[0].Level != c.level || got[0].Name != "compositor" || got[0].Detail != c.want {
			t.Errorf("%+v: got %+v", c.env, got)
		}
	}
}

func TestDoctorReadsEachTaskFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "todo.md")
	os.WriteFile(good, []byte("- [ ] One\n- [x] Two\n- [ ] Three\n"), 0o600)
	cfg := config.Default()
	cfg.Tasks.Files = []string{good, filepath.Join(dir, "gone.txt")}
	var got []Result
	add := func(l Level, name, format string, args ...any) {
		got = append(got, Result{l, name, fmt.Sprintf(format, args...)})
	}
	checkTasks(Env{Config: cfg}, add)
	if len(got) != 2 || got[0].Level != OK || !strings.Contains(got[0].Detail, "2 open") || got[1].Level != Fail {
		t.Fatalf("%+v", got)
	}
}
