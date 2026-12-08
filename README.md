# niriban

Local-first work tracker for the Niri compositor.

**Status:** phase 1 (capture): daemon, SQLite event log, Niri focus/window
collector, swayidle idle detection, browser extension, shell hooks
(bash/zsh/fish), Claude Code hooks, shared socket for the agent user, `doctor`.

## Build and test

```sh
nix develop            # go, gopls, swayidle, fuzzel, mako, node, chromium, zsh, fish
go test -race ./...
node --test extension/lib.test.mjs
nix build              # static binary in result/bin/niriban
nix flake check        # Go tests + extension tests
```

Without Nix: `CGO_ENABLED=0 go build -o bin/niriban ./cmd/niriban`.

## Try it

```sh
niriban init                       # config.toml, token, systemd user unit
systemctl --user enable --now niriban
eval "$(niriban shell-init zsh)"   # or bash; fish: niriban shell-init fish | source
niriban doctor
niriban events --since 10m
```

Browser: open `chrome://extensions` (or `brave://extensions`), enable developer
mode, "Load unpacked" → `extension/`, then paste `~/.config/niriban/token` into
the extension's options page and press "Test connection".

## NixOS

```nix
# flake inputs: niriban.url = "git+file:///path/to/niriban";  (or your remote)
# NixOS configuration: shared socket directory for the agent user
imports = [ niriban.nixosModules.default ];
services.niriban = { enable = true; owner = "alice"; agentUsers = [ "claude" ]; };

# home-manager (your user)
imports = [ niriban.homeManagerModules.default ];
services.niriban.enable = true;

# home-manager (agent user): hooks only
services.niriban = { enable = true; daemon = false; };
```
