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
