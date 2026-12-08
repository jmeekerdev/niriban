package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"regexp"
	"slices"
	"time"

	"github.com/BurntSushi/toml"
)

// Config is the user-editable configuration in config.toml.
type Config struct {
	HTTPAddr          string   `toml:"http_addr"`
	IdleSource        string   `toml:"idle_source"`
	IdleTimeout       Duration `toml:"idle_timeout"`
	HeartbeatInterval Duration `toml:"heartbeat_interval"`
	TitleDebounce     Duration `toml:"title_debounce"`
	RetentionDays     int      `toml:"retention_days"`
	MinReportMinutes  int      `toml:"min_report_minutes"`
	SwayidleCommand   []string `toml:"swayidle_command"`
	PipewireCommand   []string `toml:"pipewire_command"`
	MeetingURLs       []string `toml:"meeting_url_patterns"`
	Redact            []string `toml:"redact_patterns"`
	DeadGap           Duration `toml:"dead_gap"`
	BrowserApps       []string `toml:"browser_app_ids"`
	TerminalApps      []string `toml:"terminal_app_ids"`
	JiraProjects      []string `toml:"jira_projects"`
	Rules             []Rule   `toml:"rules"`
}

// Rule relabels or ignores matching windows/tabs; patterns are regexes and all given ones must match.
type Rule struct {
	AppID  string `toml:"app_id,omitempty"`
	URL    string `toml:"url,omitempty"`
	Title  string `toml:"title,omitempty"`
	Label  string `toml:"label,omitempty"`
	Task   string `toml:"task,omitempty"`
	Ignore bool   `toml:"ignore,omitempty"`
}

// IdleSources are the valid idle_source values (see package idle).
var IdleSources = []string{"auto", "wayland", "swayidle", "none"}

// Duration is a time.Duration that reads and writes as a string like "2m".
type Duration struct{ time.Duration }

func (d *Duration) UnmarshalText(b []byte) error {
	v, err := time.ParseDuration(string(b))
	if err != nil {
		return err
	}
	d.Duration = v
	return nil
}

func (d Duration) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// PwDump is the packaged pw-dump binary, set with -ldflags -X; it stands in for a bare "pw-dump" at run time.
var PwDump string

// PipewireArgv is pipewire_command, with a bare "pw-dump" pointed at the packaged binary when there is one.
func (c Config) PipewireArgv() []string {
	argv := slices.Clone(c.PipewireCommand)
	if len(argv) > 0 && argv[0] == "pw-dump" && PwDump != "" {
		argv[0] = PwDump
	}
	return argv
}

// Default returns the built-in configuration.
func Default() Config {
	return Config{
		HTTPAddr:          "127.0.0.1:47321",
		IdleSource:        "auto",
		IdleTimeout:       Duration{120 * time.Second},
		HeartbeatInterval: Duration{60 * time.Second},
		TitleDebounce:     Duration{5 * time.Second},
		RetentionDays:     90,
		MinReportMinutes:  10,
		SwayidleCommand:   []string{"swayidle", "-w"},
		PipewireCommand:   []string{"pw-dump", "--monitor", "--no-colors"},
		MeetingURLs:       []string{`^https://teams\.microsoft\.com/`, `^https://teams\.cloud\.microsoft/`},
		DeadGap:           Duration{3 * time.Minute},
		BrowserApps:       []string{"brave", "chromium", "google-chrome", "chrome-", "microsoft-edge", "vivaldi", "firefox"},
		TerminalApps: []string{"foot", "kitty", "Alacritty", "org.wezfurlong.wezterm", "com.mitchellh.ghostty",
			"org.gnome.Console", "org.gnome.Ptyxis", "konsole", "xterm"},
	}
}

// Load reads path over the defaults; a missing file yields the defaults.
func Load(path string) (Config, error) {
	cfg := Default()
	md, err := toml.DecodeFile(path, &cfg)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	if undec := md.Undecoded(); len(undec) > 0 {
		return cfg, fmt.Errorf("config %s: unknown keys %v", path, undec)
	}
	return cfg, cfg.Validate()
}

// Validate rejects values the daemon cannot run with.
func (c Config) Validate() error {
	switch {
	case c.IdleTimeout.Duration < 10*time.Second:
		return errors.New("idle_timeout must be at least 10s")
	case c.HeartbeatInterval.Duration < time.Second:
		return errors.New("heartbeat_interval must be at least 1s")
	case c.DeadGap.Duration < 2*c.HeartbeatInterval.Duration:
		return errors.New("dead_gap must be at least twice heartbeat_interval")
	case c.RetentionDays < 1:
		return errors.New("retention_days must be at least 1")
	case !slices.Contains(IdleSources, c.IdleSource):
		return fmt.Errorf("idle_source must be one of %v, got %q", IdleSources, c.IdleSource)
	}
	for _, p := range c.MeetingURLs {
		if _, err := regexp.Compile(p); err != nil {
			return fmt.Errorf("meeting_url_patterns: %w", err)
		}
	}
	host, _, err := net.SplitHostPort(c.HTTPAddr)
	if err != nil {
		return fmt.Errorf("http_addr: %w", err)
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("http_addr must be a loopback IP address, got %q", host)
	}
	return nil
}

// Encode renders the config as TOML.
func (c Config) Encode() ([]byte, error) {
	var buf bytes.Buffer
	err := toml.NewEncoder(&buf).Encode(c)
	return buf.Bytes(), err
}

// WriteDefault writes the default config unless the file already exists.
func WriteDefault(path string) (bool, error) {
	if _, err := os.Stat(path); err == nil {
		return false, nil
	}
	b, err := Default().Encode()
	if err != nil {
		return false, err
	}
	return true, writeFileAtomic(path, b, 0o600)
}
