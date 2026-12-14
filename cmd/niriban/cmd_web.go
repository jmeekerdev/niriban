package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/jmeekerdev/niriban/internal/config"
)

type webDeps struct {
	addr  string
	token func() (string, error)
	open  func(url string) error
	out   io.Writer
}

func runWeb(args []string) error {
	paths := config.DefaultPaths()
	cfg, err := config.Load(paths.ConfigFile())
	if err != nil {
		return err
	}
	return webRun(webDeps{addr: cfg.HTTPAddr, out: os.Stdout,
		token: func() (string, error) { return config.EnsureToken(paths.WebTokenFile()) },
		open:  func(url string) error { return exec.Command("xdg-open", url).Start() }}, args)
}

const webUsage = "usage: niriban web [-open] [-view board|day[/DATE]|week[/DATE]|review|rules|templates|reminders]"

// webRun prints the link that signs a browser in to the web UI, or opens it with -open.
func webRun(d webDeps, args []string) error {
	fs := flag.NewFlagSet("web", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	open := fs.Bool("open", false, "open the link in the default browser")
	review := fs.Bool("review", false, "go straight to the end-of-day review (as -view review)")
	view := fs.String("view", "", "open on a view: board, day, week, review, rules, templates or reminders; day/YYYY-MM-DD and week/YYYY-MM-DD open a date, rules?QUERY drafts a rule")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w\n%s", err, webUsage)
	}
	if *review {
		*view = "review"
	}
	name, _, _ := strings.Cut(*view, "?")
	if page, date, dated := strings.Cut(name, "/"); dated && (page == "day" || page == "week") {
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			return fmt.Errorf("web: %q is not a YYYY-MM-DD date\n%s", date, webUsage)
		}
		name = page
	}
	if !slices.Contains([]string{"", "board", "day", "week", "review", "rules", "templates", "reminders"}, name) {
		return fmt.Errorf("web: no view %q\n%s", *view, webUsage)
	}
	tok, err := d.token()
	if err != nil {
		return err
	}
	url := "http://" + d.addr + "/login?t=" + tok
	if *view != "" {
		url += "#" + *view // the redirect after sign-in keeps the fragment
	}
	if *open {
		return d.open(url)
	}
	_, err = fmt.Fprintln(d.out, url)
	return err
}
