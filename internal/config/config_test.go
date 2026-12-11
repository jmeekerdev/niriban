package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadMissingFileGivesDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "nope.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IdleTimeout.Duration != 120*time.Second || cfg.HTTPAddr != "127.0.0.1:47321" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadOverridesAndRejectsUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.toml")
	os.WriteFile(good, []byte("idle_timeout = \"3m\"\nretention_days = 30\n"), 0o600)
	cfg, err := Load(good)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IdleTimeout.Duration != 3*time.Minute || cfg.RetentionDays != 30 || cfg.HTTPAddr == "" {
		t.Fatalf("override failed: %+v", cfg)
	}

	bad := filepath.Join(dir, "bad.toml")
	os.WriteFile(bad, []byte("idel_timeout = \"3m\"\n"), 0o600)
	if _, err := Load(bad); err == nil {
		t.Fatal("expected unknown-key error")
	}
}

func TestDefaultRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c", "config.toml")
	if wrote, err := WriteDefault(path); err != nil || !wrote {
		t.Fatalf("WriteDefault: %v %v", wrote, err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TitleDebounce != Default().TitleDebounce {
		t.Fatalf("round trip mismatch: %+v", cfg)
	}
	if wrote, _ := WriteDefault(path); wrote {
		t.Fatal("WriteDefault overwrote an existing file")
	}
}

func TestEnsureTokenCreatesOnceWithPrivateMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token")
	a, err := EnsureToken(path)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := EnsureToken(path)
	if a != b || len(a) != 64 {
		t.Fatalf("token unstable or wrong length: %q %q", a, b)
	}
	st, _ := os.Stat(path)
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("token mode %v", st.Mode().Perm())
	}
}

func TestPathsHonourXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/x/cfg")
	t.Setenv("XDG_RUNTIME_DIR", "/run/user/7")
	p := DefaultPaths()
	if p.ConfigFile() != "/x/cfg/niriban/config.toml" || p.UserSocket() != "/run/user/7/niriban/ingest.sock" {
		t.Fatalf("paths: %+v", p)
	}
}

func TestValidateRequiresLoopbackHTTP(t *testing.T) {
	for addr, ok := range map[string]bool{"127.0.0.1:1": true, "[::1]:1": true, "0.0.0.0:1": false, "10.0.0.5:1": false, "localhost:1": false} {
		c := Default()
		c.HTTPAddr = addr
		if err := c.Validate(); (err == nil) != ok {
			t.Errorf("%s: err=%v", addr, err)
		}
	}
}

func TestValidateIdleSource(t *testing.T) {
	c := Default()
	c.IdleSource = "xscreensaver"
	if c.Validate() == nil {
		t.Fatal("bad idle_source accepted")
	}
}

func TestLoadRulesAndAttributionSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	os.WriteFile(path, []byte(`dead_gap = "5m"
jira_projects = ["OPS"]

[[rules]]
app_id = "^org\\.keepassxc"
ignore = true

[[rules]]
url = "^https://wiki\\.corp/(\\w+)"
label = "Wiki: $1"
`), 0o600)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DeadGap.Duration != 5*time.Minute || len(cfg.Rules) != 2 || !cfg.Rules[0].Ignore || cfg.Rules[1].Label != "Wiki: $1" {
		t.Fatalf("unexpected: %+v", cfg)
	}
	if len(cfg.BrowserApps) == 0 || len(cfg.TerminalApps) == 0 {
		t.Fatal("app id defaults lost")
	}
}

func TestValidateRejectsShortDeadGapAndBadMeetingPattern(t *testing.T) {
	c := Default()
	c.DeadGap.Duration = time.Minute
	if c.Validate() == nil {
		t.Error("dead_gap below 2x heartbeat accepted")
	}
	c = Default()
	c.MeetingURLs = []string{"("}
	if c.Validate() == nil {
		t.Error("bad meeting pattern accepted")
	}
}

func TestPipewireArgvUsesPackagedBinary(t *testing.T) {
	c := Default()
	if got := c.PipewireArgv()[0]; got != "pw-dump" {
		t.Fatalf("unpackaged: got %q", got)
	}
	defer func(old string) { PwDump = old }(PwDump)
	PwDump = "/nix/store/x-pipewire/bin/pw-dump"
	if got := c.PipewireArgv()[0]; got != PwDump {
		t.Fatalf("packaged: got %q", got)
	}
	if c.PipewireCommand[0] != "pw-dump" {
		t.Fatal("PipewireArgv changed the config itself")
	}
	c.PipewireCommand = []string{"/opt/pw-dump", "--monitor"}
	if got := c.PipewireArgv()[0]; got != "/opt/pw-dump" {
		t.Fatalf("custom command was replaced: %q", got)
	}
}

func TestJiraSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	os.WriteFile(path, []byte(`[jira]
url = "https://acme.atlassian.net/"
email = "me@acme.test"
token_file = "/run/secrets/jira"
default_project = "OPS"
`), 0o600)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	j := cfg.Jira
	if !j.Enabled() || j.URL != "https://acme.atlassian.net/" || j.DefaultProject != "OPS" || j.IssueType != "Task" || len(j.Launch) != 3 || j.WorklogRound != 15 || !j.RemoveEmptyWorkspaces || !j.FinishOnDone {
		t.Fatalf("unexpected: %+v", j)
	}
	if Default().Jira.Enabled() {
		t.Fatal("jira enabled by default")
	}
}

func TestValidateJira(t *testing.T) {
	for name, mod := range map[string]func(*Jira){
		"http url":     func(j *Jira) { j.URL = "http://acme.atlassian.net" },
		"no email":     func(j *Jira) { j.Email = "" },
		"no token":     func(j *Jira) { j.TokenFile = "" },
		"no root":      func(j *Jira) { j.WorkspaceRoot = "" },
		"empty launch": func(j *Jira) { j.Launch = [][]string{{}} },
		"bad project":  func(j *Jira) { j.DefaultProject = "ops" },
		"no rounding":  func(j *Jira) { j.WorklogRound = 0 },
	} {
		c := Default()
		c.Jira.URL, c.Jira.Email, c.Jira.TokenFile = "https://acme.atlassian.net", "me@acme.test", "/t"
		mod(&c.Jira)
		if c.Validate() == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestJiraTokenIsTrimmedAndMustExist(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "tok"), []byte("abc\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "empty"), []byte("\n"), 0o600)
	if tok, err := (Jira{TokenFile: filepath.Join(dir, "tok")}).Token(); err != nil || tok != "abc" {
		t.Fatalf("token %q %v", tok, err)
	}
	for _, f := range []string{"empty", "missing"} {
		if _, err := (Jira{TokenFile: filepath.Join(dir, f)}).Token(); err == nil {
			t.Errorf("%s token accepted", f)
		}
	}
}

func TestJiraCommandsFillPlaceholders(t *testing.T) {
	t.Setenv("HOME", "/home/me")
	j := Default().Jira
	if d := j.TicketDir("OPS-12"); d != "/home/me/work/OPS-12" {
		t.Fatalf("dir %q", d)
	}
	cmds := j.Commands("OPS-12", "https://x/browse/OPS-12")
	if len(cmds) != 2 || cmds[0][1] != "https://x/browse/OPS-12" || cmds[1][2] != "/home/me/work/OPS-12" {
		t.Fatalf("without ai_user: %q", cmds)
	}
	j.AIUser = "ai"
	cmds = j.Commands("OPS-12", "u")
	if len(cmds) != 3 || cmds[2][6] != "ai" || cmds[2][10] != `cd '/home/me/work/OPS-12' && exec "$SHELL" -l` {
		t.Fatalf("with ai_user: %q", cmds)
	}
}

func TestNudgeSettings(t *testing.T) {
	n := Default().Nudges
	if !n.Enabled || n.AwayMin.Duration != 5*time.Minute || n.AwayMax.Duration != time.Hour || n.LockMin.Duration != time.Minute ||
		n.DayStart.Duration != 8*time.Hour || n.DayEnd.Duration != 17*time.Hour || n.Gap.Duration != 45*time.Minute ||
		n.Midday.Duration != 13*time.Hour || n.CheckLong.Duration != 2*time.Hour || n.CheckUntasked.Duration != 20*time.Minute ||
		n.StalledDays != 3 || n.QuietEnd.Duration != 0 {
		t.Fatalf("defaults %+v", n)
	}
	path := filepath.Join(t.TempDir(), "c.toml")
	os.WriteFile(path, []byte("[nudges]\nday_end = \"16:30\"\naway_min = \"10m\"\nquiet_start = \"12:00\"\nquiet_end = \"13:00\"\ncheck_untasked = \"0s\"\n"), 0o600)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Nudges.DayEnd.Duration != 16*time.Hour+30*time.Minute || cfg.Nudges.AwayMin.Duration != 10*time.Minute ||
		cfg.Nudges.QuietStart.Duration != 12*time.Hour || cfg.Nudges.QuietEnd.Duration != 13*time.Hour || cfg.Nudges.CheckUntasked.Duration != 0 {
		t.Fatalf("loaded %+v", cfg.Nudges)
	}
	if b, _ := cfg.Nudges.DayEnd.MarshalText(); string(b) != "16:30" {
		t.Fatalf("marshal %q", b)
	}
}

func TestValidateNudges(t *testing.T) {
	for name, mod := range map[string]func(*Nudges){
		"end before start": func(n *Nudges) { n.DayEnd = n.DayStart },
		"max below min":    func(n *Nudges) { n.AwayMax = n.AwayMin },
		"no minimum":       func(n *Nudges) { n.AwayMin.Duration = 0 },
		"quiet backwards":  func(n *Nudges) { n.QuietStart.Duration, n.QuietEnd.Duration = 13*time.Hour, 12*time.Hour },
		"negative gap":     func(n *Nudges) { n.Gap.Duration = -time.Minute },
		"negative check":   func(n *Nudges) { n.CheckLong.Duration = -time.Minute },
		"negative stalled": func(n *Nudges) { n.StalledDays = -1 },
		"negative lock":    func(n *Nudges) { n.LockMin.Duration = -time.Minute },
	} {
		c := Default()
		mod(&c.Nudges)
		if c.Validate() == nil {
			t.Errorf("%s accepted", name)
		}
	}
	for _, s := range []string{"25:00", "8", "08:60", "noon"} {
		var c Clock
		if c.UnmarshalText([]byte(s)) == nil {
			t.Errorf("clock %q accepted", s)
		}
	}
}

func TestLoadReadsEditableRulesBesideConfig(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[[rules]]\napp_id = \"^fixed$\"\nignore = true\n"), 0o600)
	want := []Rule{{URL: `^https://wiki\.corp/(\w+)`, Label: "Wiki: $1"}, {Title: "Bank", Ignore: true}}
	if err := SaveRules(filepath.Join(dir, "rules.toml"), want); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(filepath.Join(dir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Rules) != 1 || cfg.Rules[0].AppID != "^fixed$" {
		t.Fatalf("config rules: %+v", cfg.Rules)
	}
	if len(cfg.UserRules) != 2 || cfg.UserRules[0] != want[0] || cfg.UserRules[1] != want[1] {
		t.Fatalf("editable rules: %+v", cfg.UserRules)
	}
}

func TestLoadRulesMissingIsEmptyAndUnknownKeysFail(t *testing.T) {
	dir := t.TempDir()
	if rs, err := LoadRules(filepath.Join(dir, "rules.toml")); err != nil || len(rs) != 0 {
		t.Fatalf("missing file: %v %v", rs, err)
	}
	bad := filepath.Join(dir, "bad.toml")
	os.WriteFile(bad, []byte("[[rules]]\nurl = \"x\"\nlabl = \"y\"\n"), 0o600)
	if _, err := LoadRules(bad); err == nil {
		t.Fatal("unknown key accepted")
	}
}

func TestSaveRulesEmptyListRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "rules.toml")
	if err := SaveRules(path, nil); err != nil {
		t.Fatal(err)
	}
	if rs, err := LoadRules(path); err != nil || len(rs) != 0 {
		t.Fatalf("got %v %v", rs, err)
	}
}

func TestValidateCompositor(t *testing.T) {
	c := Default()
	if c.Compositor != "auto" {
		t.Fatalf("default compositor %q", c.Compositor)
	}
	for _, name := range []string{"auto", "niri", "sway", "hyprland", "none"} {
		c.Compositor = name
		if err := c.Validate(); err != nil {
			t.Errorf("%s rejected: %v", name, err)
		}
	}
	c.Compositor = "mutter"
	if c.Validate() == nil {
		t.Fatal("bad compositor accepted")
	}
}

func TestTaskFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.toml")
	os.WriteFile(path, []byte("[tasks]\nfiles = [\"~/notes/todo.md\", \"/srv/todo.txt\"]\n"), 0o600)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := os.UserHomeDir()
	if got := cfg.Tasks.Paths(); len(got) != 2 || got[0] != filepath.Join(h, "notes/todo.md") || got[1] != "/srv/todo.txt" || !cfg.Tasks.FinishOnDone {
		t.Fatalf("tasks %+v %v", cfg.Tasks, got)
	}
	if len(Default().Tasks.Files) != 0 {
		t.Fatal("task files by default")
	}
}

func TestValidateTaskFiles(t *testing.T) {
	for name, files := range map[string][]string{
		"empty":    {""},
		"relative": {"todo.md"},
		"type":     {"/x/todo.org"},
	} {
		c := Default()
		c.Tasks.Files = files
		if c.Validate() == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
