package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/jira"
	"github.com/jmeekerdev/niriban/internal/ticketws"
	"github.com/jmeekerdev/niriban/internal/wm"
	"github.com/jmeekerdev/niriban/internal/wm/detect"
)

const jiraUsage = `usage:
  niriban jira status                                   is Jira configured, and its default project
  niriban jira mine [-json]                             your open tickets
  niriban jira search [-json] TEXT|KEY                  open tickets not assigned to you, or one by key
  niriban jira create [-project P] [-type T] [-json] SUMMARY...   a new ticket assigned to you
  niriban jira open [-template ID] KEY                  a workspace named KEY in <workspace_root>/KEY, running the
                                                        template that matches KEY (templates/*.toml), else jira.launch
  niriban jira close KEY                                drop the workspace's name`

type jiraAPI interface {
	Mine() ([]jira.Issue, error)
	Search(q string) ([]jira.Issue, error)
	Create(project, issueType, summary string) (jira.Issue, error)
	Browse(key string) string
}

type jiraDeps struct {
	cfg       config.Jira
	api       func() (jiraAPI, error)
	control   func() (wm.Control, error)
	out       io.Writer
	state     string // where each ticket's launched windows are recorded; "" keeps no record
	templates string // the workspace templates directory
}

func runJira(args []string) error {
	cfg, err := config.Load(config.DefaultPaths().ConfigFile())
	if err != nil {
		return err
	}
	j := cfg.Jira
	api := func() (jiraAPI, error) {
		tok, err := j.Token()
		if err != nil {
			return nil, err
		}
		return jira.New(j.URL, j.Email, tok), nil
	}
	state := filepath.Join(config.DefaultPaths().RuntimeDir, "workspaces") // window ids die with the session, as does this
	return jiraRun(&jiraDeps{cfg: j, api: api, control: compositorControl(cfg.Compositor), out: os.Stdout, state: state, templates: config.DefaultPaths().TemplatesDir()}, args)
}

func jiraRun(d *jiraDeps, args []string) error {
	if len(args) == 0 {
		return errors.New(jiraUsage)
	}
	fs := flag.NewFlagSet("jira "+args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asJSON := fs.Bool("json", false, "print JSON")
	project := fs.String("project", d.cfg.DefaultProject, "project key (create)")
	typ := fs.String("type", d.cfg.IssueType, "issue type (create)")
	tpl := fs.String("template", "", "workspace template ID (open)")
	if err := fs.Parse(args[1:]); err != nil {
		return fmt.Errorf("%w\n%s", err, jiraUsage)
	}
	text := strings.Join(fs.Args(), " ")
	if args[0] == "status" {
		return json.NewEncoder(d.out).Encode(struct {
			Enabled        bool   `json:"enabled"`
			DefaultProject string `json:"default_project"`
		}{d.cfg.Enabled(), d.cfg.DefaultProject})
	}
	if !d.cfg.Enabled() {
		return errors.New("jira is not configured: set [jira] url, email and token_file in config.toml")
	}
	switch args[0] {
	case "mine", "search", "create":
		return jiraQuery(d, args[0], text, *project, *typ, *asJSON)
	case "open", "close":
		key := strings.ToUpper(text)
		if !ticketws.IsTicket(key) {
			return fmt.Errorf("jira %s: %q is not a ticket key", args[0], text)
		}
		req, err := d.control()
		if err != nil {
			return err
		}
		if args[0] == "close" {
			return ticketws.Close(req, key)
		}
		launch, err := d.launchFor(key, *tpl)
		if err != nil {
			return err
		}
		api, err := d.api()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(d.cfg.TicketDir(key), 0o775); err != nil {
			return err
		}
		had := d.loadLaunched(key)
		got, err := ticketws.Open(req, key, d.cfg.Fill(launch, key, api.Browse(key)), had)
		if err := d.saveLaunched(key, got); err != nil {
			fmt.Fprintln(os.Stderr, "niriban: could not record the ticket's windows:", err)
		}
		return err
	}
	return fmt.Errorf("unknown jira command %q\n%s", args[0], jiraUsage)
}

// compositorControl finds the running compositor when a ticket workspace is first needed.
func compositorControl(pref string) func() (wm.Control, error) {
	return func() (wm.Control, error) {
		c, err := detect.Find(pref, os.Getenv)
		if err == nil && c == nil {
			err = errors.New("ticket workspaces need a compositor, but config.toml sets compositor = none")
		}
		if err != nil {
			return nil, err
		}
		return c, nil
	}
}

// launchFor is the named template's launch list, else the best match for key, else jira.launch.
func (d *jiraDeps) launchFor(key, id string) ([][]string, error) {
	ts, err := config.LoadTemplates(d.templates)
	if err != nil {
		fmt.Fprintln(os.Stderr, "niriban:", err)
	}
	if id != "" {
		i := slices.IndexFunc(ts, func(t config.Template) bool { return t.ID == id })
		if i < 0 {
			return nil, fmt.Errorf("jira open: no template %q in %s", id, d.templates)
		}
		return ts[i].Launch, nil
	}
	if t := config.PickTemplate(ts, key); t != nil {
		return t.Launch, nil
	}
	return d.cfg.Launch, nil
}

// loadLaunched reads the windows a ticket's launch commands opened; a missing or bad record is empty.
func (d *jiraDeps) loadLaunched(key string) ticketws.Launched {
	var l ticketws.Launched
	if d.state != "" {
		if b, err := os.ReadFile(filepath.Join(d.state, key+".json")); err == nil {
			json.Unmarshal(b, &l)
		}
	}
	return l
}

func (d *jiraDeps) saveLaunched(key string, l ticketws.Launched) error {
	if d.state == "" || l == nil { // nil: Open failed before it knew anything
		return nil
	}
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(d.state, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(d.state, key+".json"), b, 0o600)
}

func jiraQuery(d *jiraDeps, cmd, text, project, typ string, asJSON bool) error {
	if cmd != "mine" && text == "" {
		return fmt.Errorf("jira %s: give the text", cmd)
	}
	if cmd == "create" && project == "" {
		return errors.New("jira create: give -project or set jira.default_project")
	}
	api, err := d.api()
	if err != nil {
		return err
	}
	var issues []jira.Issue
	switch cmd {
	case "mine":
		issues, err = api.Mine()
	case "search":
		issues, err = api.Search(text)
	case "create":
		var i jira.Issue
		if i, err = api.Create(strings.ToUpper(project), typ, text); err == nil && asJSON {
			return json.NewEncoder(d.out).Encode(i)
		}
		issues = []jira.Issue{i}
	}
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(d.out).Encode(issues)
	}
	tw := tabwriter.NewWriter(d.out, 0, 4, 2, ' ', 0)
	for _, i := range issues {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", i.Key, i.Status, i.Summary)
	}
	return tw.Flush()
}
