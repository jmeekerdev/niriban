// Package config resolves niriban's XDG paths, loads config.toml and manages the extension token.
package config

import (
	"os"
	"path/filepath"
	"strconv"
)

// SharedDir is the system directory holding the shared ingest socket and outbox.
const SharedDir = "/var/lib/niriban"

// Paths are the filesystem locations niriban uses for the current user.
type Paths struct {
	ConfigDir  string
	DataDir    string
	RuntimeDir string
	SharedDir  string
}

// DefaultPaths derives paths from XDG environment variables with standard fallbacks.
func DefaultPaths() Paths {
	home, _ := os.UserHomeDir()
	return Paths{
		ConfigDir:  filepath.Join(xdg("XDG_CONFIG_HOME", filepath.Join(home, ".config")), "niriban"),
		DataDir:    filepath.Join(xdg("XDG_DATA_HOME", filepath.Join(home, ".local", "share")), "niriban"),
		RuntimeDir: filepath.Join(xdg("XDG_RUNTIME_DIR", filepath.Join(os.TempDir(), "niriban-"+strconv.Itoa(os.Getuid()))), "niriban"),
		SharedDir:  SharedDir,
	}
}

func xdg(name, fallback string) string {
	if v := os.Getenv(name); v != "" && filepath.IsAbs(v) {
		return v
	}
	return fallback
}

func (p Paths) ConfigFile() string   { return filepath.Join(p.ConfigDir, "config.toml") }
func (p Paths) TokenFile() string    { return filepath.Join(p.ConfigDir, "token") }
func (p Paths) WebTokenFile() string { return filepath.Join(p.ConfigDir, "web-token") }
func (p Paths) TemplatesDir() string { return filepath.Join(p.ConfigDir, "templates") }
func (p Paths) DBFile() string       { return filepath.Join(p.DataDir, "niriban.db") }
func (p Paths) UserSocket() string   { return filepath.Join(p.RuntimeDir, "ingest.sock") }
func (p Paths) StateSocket() string  { return filepath.Join(p.RuntimeDir, "state.sock") }
func (p Paths) SharedSocket() string { return filepath.Join(p.SharedDir, "ingest.sock") }
func (p Paths) OutboxDir() string    { return filepath.Join(p.SharedDir, "outbox") }
func (p Paths) RulesFile() string    { return RulesFileFor(p.ConfigFile()) }

// RemindersFile holds the daily goal and reminder rules; RemindersMemory what fired, so restarts don't repeat it.
func (p Paths) RemindersFile() string   { return filepath.Join(p.ConfigDir, "reminders.toml") }
func (p Paths) RemindersMemory() string { return filepath.Join(p.DataDir, "reminders.json") }
