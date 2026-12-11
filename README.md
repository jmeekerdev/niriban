# niriban

Local-first work tracker for the Niri compositor.

**Status:** phase 1 (capture): daemon, SQLite event log, Niri focus/window
collector, native Wayland input-idle detection, browser extension, shell hooks
(bash/zsh/fish), Claude Code hooks, shared socket for the agent user, `doctor`.
Phase 2 (attribution): `niriban today`, `niriban timeline`, and a live
state stream for status bars (`niriban state`). Jira tickets, ticket workspaces and
worklogs; a Quickshell shell (`shell/`); and a local web UI with a planning board,
a day editor, a week report, a rule editor and a workspace template editor (`niriban web`).

## Build and test

```sh
nix develop            # go, gopls, wayland-info, swayidle (fallback testing), fuzzel, mako, node, chromium, zsh, fish
go test -race ./...
node --test extension/*.test.mjs
node --test internal/web/tests/*.test.mjs
nix build              # static binary in result/bin/niriban
nix flake check        # Go tests + extension, shell and web UI tests
```

Without Nix: `CGO_ENABLED=0 go build -o bin/niriban ./cmd/niriban`.

## Install

See [INSTALL.md](INSTALL.md) for NixOS/home-manager, other distros, the
browser extension, agent-user setup and configuration.

Quick try from a checkout:

```sh
CGO_ENABLED=0 go build -o ~/.local/bin/niriban ./cmd/niriban
niriban init && systemctl --user daemon-reload && systemctl --user enable --now niriban
eval "$(niriban shell-init zsh)"   # bash: same; fish: niriban shell-init fish | source
niriban doctor
```

## License

MIT, see [LICENSE](LICENSE).
