package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// Config is the user-editable configuration in config.toml.
type Config struct {
	HTTPAddr          string   `toml:"http_addr"`
	Compositor        string   `toml:"compositor"`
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
	UserRules         []Rule   `toml:"-"` // from rules.toml beside config.toml, which the web UI edits
	Jira              Jira     `toml:"jira"`
	Tasks             Tasks    `toml:"tasks"`
	Nudges            Nudges   `toml:"nudges"`
}

// Nudges bounds when niriban asks questions; a zero check, midday or stalled_days turns that prompt off.
type Nudges struct {
	Enabled       bool     `toml:"enabled"`
	AwayMin       Duration `toml:"away_min"` // ask about absences at least this long...
	AwayMax       Duration `toml:"away_max"` // ...and no longer
	LockMin       Duration `toml:"lock_min"` // after a lock, ask from this long with no upper limit; 0 treats locks like other absences
	DayStart      Clock    `toml:"day_start"`
	DayEnd        Clock    `toml:"day_end"` // the end-of-day review is offered from here
	Gap           Duration `toml:"gap"`     // between check-ins and plan prompts
	QuietStart    Clock    `toml:"quiet_start"`
	QuietEnd      Clock    `toml:"quiet_end"`      // no prompts from quiet_start until here; unset means none
	Midday        Clock    `toml:"midday"`         // the drift check
	CheckLong     Duration `toml:"check_long"`     // "still on it?" after this long on one task
	CheckUntasked Duration `toml:"check_untasked"` // "what is this?" after this long on no task
	StalledDays   int      `toml:"stalled_days"`   // a ticket untouched this many days is stalled
}

func (n Nudges) validate() error {
	switch {
	case n.AwayMin.Duration <= 0:
		return errors.New("nudges.away_min must be positive")
	case n.AwayMax.Duration <= n.AwayMin.Duration:
		return errors.New("nudges.away_max must be longer than away_min")
	case n.DayEnd.Duration <= n.DayStart.Duration:
		return errors.New("nudges.day_end must be after day_start")
	case n.QuietEnd.Duration < n.QuietStart.Duration:
		return errors.New("nudges.quiet_end must be after quiet_start")
	case n.Gap.Duration < 0 || n.CheckLong.Duration < 0 || n.CheckUntasked.Duration < 0 || n.StalledDays < 0 || n.LockMin.Duration < 0:
		return errors.New("nudges: gap, check_long, check_untasked, stalled_days and lock_min must not be negative")
	}
	return nil
}

// Jira connects to a Jira Cloud site; it is off until url is set.
type Jira struct {
	URL                   string     `toml:"url"`
	Email                 string     `toml:"email"`
	TokenFile             string     `toml:"token_file"`      // holds an Atlassian API token
	DefaultProject        string     `toml:"default_project"` // for tickets niriban creates
	IssueType             string     `toml:"issue_type"`
	WorkspaceRoot         string     `toml:"workspace_root"`          // each ticket's folder is <root>/<KEY>
	AIUser                string     `toml:"ai_user"`                 // fills {ai_user}; launch entries using it are skipped when empty
	Launch                [][]string `toml:"launch"`                  // run on a ticket's new workspace, with {key} {url} {dir} {ai_user}
	WorklogRound          int        `toml:"worklog_round_minutes"`   // worklogs round each ticket's day to the nearest this many minutes
	RemoveEmptyWorkspaces bool       `toml:"remove_empty_workspaces"` // unname a ticket workspace when its last window closes
	FinishOnDone          bool       `toml:"finish_on_done"`          // a ticket marked Done on the board moves to Done in Jira
}

// TicketDir is the ticket's folder under workspace_root; a leading ~/ means the home directory.
func (j Jira) TicketDir(key string) string { return filepath.Join(home(j.WorkspaceRoot), key) }

// Commands fills jira.launch's placeholders for one ticket.
func (j Jira) Commands(key, url string) [][]string { return j.Fill(j.Launch, key, url) }

// Fill fills a launch list's placeholders for one ticket, skipping {ai_user} commands when it is unset.
func (j Jira) Fill(launch [][]string, key, url string) [][]string {
	r := strings.NewReplacer("{key}", key, "{url}", url, "{dir}", j.TicketDir(key), "{ai_user}", j.AIUser)
	var out [][]string
	for _, argv := range launch {
		if j.AIUser == "" && slices.ContainsFunc(argv, func(a string) bool { return strings.Contains(a, "{ai_user}") }) {
			continue
		}
		cmd := make([]string, len(argv))
		for i, a := range argv {
			cmd[i] = r.Replace(a)
		}
		out = append(out, cmd)
	}
	return out
}

func home(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		h, _ := os.UserHomeDir()
		return filepath.Join(h, rest)
	}
	return path
}

// Enabled reports whether a Jira site is configured.
func (j Jira) Enabled() bool { return j.URL != "" }

// Token reads the API token from token_file; a leading ~/ means the home directory.
func (j Jira) Token() (string, error) {
	path := home(j.TokenFile)
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("jira token: %w", err)
	}
	if tok := strings.TrimSpace(string(b)); tok != "" {
		return tok, nil
	}
	return "", fmt.Errorf("jira token: %s is empty", path)
}

var jiraProject = regexp.MustCompile(`^[A-Z][A-Z0-9_]+$`)

func (j Jira) validate() error {
	switch {
	case !j.Enabled():
		return nil
	case !strings.HasPrefix(j.URL, "https://"):
		return errors.New("jira.url must start with https://")
	case j.Email == "" || j.TokenFile == "":
		return errors.New("jira needs email and token_file")
	case j.WorkspaceRoot == "":
		return errors.New("jira.workspace_root must not be empty")
	case slices.ContainsFunc(j.Launch, func(a []string) bool { return len(a) == 0 }):
		return errors.New("jira.launch entries must not be empty")
	case j.WorklogRound < 1 || j.WorklogRound > 240:
		return errors.New("jira.worklog_round_minutes must be 1 to 240")
	case j.DefaultProject != "" && !jiraProject.MatchString(j.DefaultProject):
		return fmt.Errorf("jira.default_project must be a project key like OPS, got %q", j.DefaultProject)
	}
	return nil
}

// Tasks lists local task files: Markdown checklists (.md) or todo.txt (.txt).
type Tasks struct {
	Files        []string `toml:"files"`
	FinishOnDone bool     `toml:"finish_on_done"` // Done on the board checks the item off in its file
}

// Paths are the task files with a leading ~/ expanded.
func (t Tasks) Paths() []string {
	out := make([]string, 0, len(t.Files))
	for _, f := range t.Files {
		out = append(out, home(f))
	}
	return out
}

func (t Tasks) validate() error {
	for _, f := range t.Files {
		switch ext := strings.ToLower(filepath.Ext(f)); {
		case !filepath.IsAbs(home(f)):
			return fmt.Errorf("tasks.files: %q must be an absolute path or start with ~/", f)
		case ext != ".md" && ext != ".txt":
			return fmt.Errorf("tasks.files: %q must end in .md (a Markdown checklist) or .txt (todo.txt)", f)
		}
	}
	return nil
}

// Rule relabels or ignores matching windows/tabs; patterns are regexes and all given ones must match.
type Rule struct {
	AppID  string `toml:"app_id,omitempty" json:"app_id"`
	URL    string `toml:"url,omitempty" json:"url"`
	Title  string `toml:"title,omitempty" json:"title"`
	Label  string `toml:"label,omitempty" json:"label"`
	Task   string `toml:"task,omitempty" json:"task"`
	Ignore bool   `toml:"ignore,omitempty" json:"ignore"`
}

// Compositors are the valid compositor values: auto detects the running one, none records no windows.
var Compositors = []string{"auto", "niri", "sway", "hyprland", "none"}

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

// Clock is a time of day like "17:30", held as its offset from midnight.
type Clock struct{ time.Duration }

func (c *Clock) UnmarshalText(b []byte) error {
	t, err := time.Parse("15:04", string(b))
	if err != nil {
		return fmt.Errorf("want HH:MM, got %q", b)
	}
	c.Duration = time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute
	return nil
}

func (c Clock) MarshalText() ([]byte, error) {
	return fmt.Appendf(nil, "%02d:%02d", int(c.Hours()), int(c.Minutes())%60), nil
}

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
		Compositor:        "auto",
		IdleSource:        "auto",
		IdleTimeout:       Duration{120 * time.Second},
		HeartbeatInterval: Duration{60 * time.Second},
		TitleDebounce:     Duration{5 * time.Second},
		RetentionDays:     90,
		MinReportMinutes:  10,
		SwayidleCommand:   []string{"swayidle", "-w"},
		PipewireCommand:   []string{"pw-dump", "--monitor", "--no-colors"},
		MeetingURLs:       []string{`^https://teams\.microsoft\.com/`, `^https://teams\.cloud\.microsoft/`, `^https://app\.slack\.com/`},
		DeadGap:           Duration{3 * time.Minute},
		BrowserApps:       []string{"brave", "chromium", "google-chrome", "chrome-", "microsoft-edge", "vivaldi", "firefox"},
		TerminalApps: []string{"foot", "kitty", "Alacritty", "org.wezfurlong.wezterm", "com.mitchellh.ghostty",
			"org.gnome.Console", "org.gnome.Ptyxis", "konsole", "xterm"},
		Jira: Jira{IssueType: "Task", WorkspaceRoot: "~/work", WorklogRound: 15, RemoveEmptyWorkspaces: true, FinishOnDone: true, Launch: [][]string{
			{"xdg-open", "{url}"},
			{"alacritty", "--working-directory", "{dir}"},
			{"alacritty", "--working-directory", "{dir}", "-e", "sudo", "-iu", "{ai_user}", "--", "sh", "-c", `cd '{dir}' && exec "$SHELL" -l`},
		}},
		Tasks: Tasks{FinishOnDone: true},
		Nudges: Nudges{Enabled: true, AwayMin: Duration{5 * time.Minute}, AwayMax: Duration{time.Hour}, LockMin: Duration{time.Minute},
			DayStart: Clock{8 * time.Hour}, DayEnd: Clock{17 * time.Hour}, Gap: Duration{45 * time.Minute},
			Midday: Clock{13 * time.Hour}, CheckLong: Duration{2 * time.Hour}, CheckUntasked: Duration{20 * time.Minute},
			StalledDays: 3},
	}
}

// Load reads path over the defaults; a missing file yields the defaults.
func Load(path string) (Config, error) {
	cfg := Default()
	md, err := toml.DecodeFile(path, &cfg)
	if errors.Is(err, fs.ErrNotExist) {
		cfg.UserRules, err = LoadRules(RulesFileFor(path))
		return cfg, err
	}
	if err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	if undec := md.Undecoded(); len(undec) > 0 {
		return cfg, fmt.Errorf("config %s: unknown keys %v", path, undec)
	}
	if cfg.UserRules, err = LoadRules(RulesFileFor(path)); err != nil {
		return cfg, err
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
	case !slices.Contains(Compositors, c.Compositor):
		return fmt.Errorf("compositor must be one of %v, got %q", Compositors, c.Compositor)
	case !slices.Contains(IdleSources, c.IdleSource):
		return fmt.Errorf("idle_source must be one of %v, got %q", IdleSources, c.IdleSource)
	}
	for _, p := range c.MeetingURLs {
		if _, err := regexp.Compile(p); err != nil {
			return fmt.Errorf("meeting_url_patterns: %w", err)
		}
	}
	if err := c.Jira.validate(); err != nil {
		return err
	}
	if err := c.Tasks.validate(); err != nil {
		return err
	}
	if err := c.Nudges.validate(); err != nil {
		return err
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
