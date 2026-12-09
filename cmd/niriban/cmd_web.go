package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"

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

// webRun prints the link that signs a browser in to the web UI, or opens it with -open.
func webRun(d webDeps, args []string) error {
	fs := flag.NewFlagSet("web", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	open := fs.Bool("open", false, "open the link in the default browser")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w\nusage: niriban web [-open]", err)
	}
	tok, err := d.token()
	if err != nil {
		return err
	}
	url := "http://" + d.addr + "/login?t=" + tok
	if *open {
		return d.open(url)
	}
	_, err = fmt.Fprintln(d.out, url)
	return err
}
