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
