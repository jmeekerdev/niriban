package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jmeekerdev/niriban/internal/config"
	"github.com/jmeekerdev/niriban/internal/shellhook"
)

func runShellInit(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: shell-init bash|zsh|fish|claude")
	}
	if args[0] == "claude" {
		fmt.Print(shellhook.ClaudeSettings)
		return nil
	}
	s, err := shellhook.Script(args[0])
	if err != nil {
		return err
	}
	fmt.Print(s)
	return nil
}

const unitTemplate = `[Unit]
Description=niriban work tracker
PartOf=graphical-session.target
After=graphical-session.target

[Service]
ExecStart=%s daemon
Restart=on-failure
RestartSec=5

[Install]
WantedBy=graphical-session.target
`

func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	noUnit := fs.Bool("no-systemd", false, "skip writing the systemd user unit")
	fs.Parse(args)

	paths := config.DefaultPaths()
	if wrote, err := config.WriteDefault(paths.ConfigFile()); err != nil {
		return err
	} else if wrote {
		fmt.Println("wrote", paths.ConfigFile())
	}
	tok, err := config.EnsureToken(paths.TokenFile())
	if err != nil {
		return err
	}
	fmt.Println("token in", paths.TokenFile())

	if !*noUnit {
		if err := writeUnit(); err != nil {
			return err
		}
	}
	fmt.Printf(`
Next steps:
  1. Shell hooks (each user, incl. the agent user):
       bash: eval "$(niriban shell-init bash)"   in ~/.bashrc
       zsh:  eval "$(niriban shell-init zsh)"    in ~/.zshrc
       fish: niriban shell-init fish | source    in ~/.config/fish/config.fish
  2. Claude Code hooks (agent user): merge "niriban shell-init claude" into ~/.claude/settings.json
  3. Browser: load extension/ unpacked, then paste this token in its options page:
       %s
  4. Shared socket for the agent user (once, as root):
       groupadd -f niriban && usermod -aG niriban <agent-user>
       install -d -m 2710 -o %s -g niriban %s
  5. systemctl --user enable --now niriban && niriban doctor
`, tok, os.Getenv("USER"), config.SharedDir)
	return nil
}

func writeUnit() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(self); err == nil {
		self = resolved
	}
	if strings.HasPrefix(self, "/nix/store/") {
		fmt.Println("note: the binary is in the Nix store, so this unit will not follow upgrades; define the service in your NixOS or home-manager config instead (INSTALL.md, A or A2), or rerun with --no-systemd")
	}
	dir := filepath.Join(filepath.Dir(config.DefaultPaths().ConfigDir), "systemd", "user")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, "niriban.service")
	if err := os.WriteFile(path, []byte(fmt.Sprintf(unitTemplate, self)), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", path)
	return nil
}
