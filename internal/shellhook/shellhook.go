// Package shellhook embeds the shell and Claude Code hook snippets that `niriban shell-init` prints.
package shellhook

import (
	_ "embed"
	"fmt"
)

var (
	//go:embed bash.sh
	bash string
	//go:embed zsh.zsh
	zsh string
	//go:embed fish.fish
	fish string
	//go:embed claude-settings.json
	ClaudeSettings string
)

// Shells lists the supported shells.
var Shells = []string{"bash", "zsh", "fish"}

// Script returns the hook code for shell.
func Script(shell string) (string, error) {
	switch shell {
	case "bash":
		return bash, nil
	case "zsh":
		return zsh, nil
	case "fish":
		return fish, nil
	}
	return "", fmt.Errorf("unsupported shell %q (want one of %v)", shell, Shells)
}
