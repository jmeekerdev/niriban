{
  description = "niriban: local-first work tracker for the Niri compositor";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAll = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAll (pkgs: rec {
        niriban = pkgs.callPackage ./nix/package.nix { };
        niriban-shell = pkgs.callPackage ./nix/shell-package.nix { inherit niriban; };
        default = niriban;
      });

      checks = forAll (pkgs: {
        package = self.packages.${pkgs.system}.niriban;
        shell = self.packages.${pkgs.system}.niriban-shell;
        shell-tests = pkgs.runCommand "niriban-shell-tests" { nativeBuildInputs = [ pkgs.nodejs ]; } ''
          cp -r ${./shell} shell && cd shell
          node --test tests/*.test.mjs
          for f in dev/*.mjs; do node --check "$f"; done
          touch $out
        '';
        web-tests = pkgs.runCommand "niriban-web-tests" { nativeBuildInputs = [ pkgs.nodejs ]; } ''
          cp -r ${./internal/web} web && cd web
          node --test tests/*.test.mjs
          node --check static/app.js
          touch $out
        '';
        release = pkgs.runCommand "niriban-release-tests" { nativeBuildInputs = [ pkgs.git ]; } ''
          bash ${./scripts}/release_test.sh && touch $out
        '';
        extension = pkgs.runCommand "niriban-extension-tests" { nativeBuildInputs = [ pkgs.nodejs ]; } ''
          cp -r ${./extension} ext && cd ext
          node --test lib.test.mjs media.test.mjs
          for f in background.js content.js options.js media.js relay.js; do node --check "$f"; done
          touch $out
        '';
      });

      devShells = forAll (pkgs: {
        default = pkgs.mkShell {
          packages = with pkgs; [ go gopls gotools sqlite wayland-utils swayidle fuzzel mako libnotify nodejs chromium zsh fish
            quickshell sway grim dbus ];
          env.CGO_ENABLED = "0";
        };
        # scripts/wm-live-test.sh: real sway, niri and Hyprland (the last two nested in headless mutter) for live tests.
        live = pkgs.mkShell {
          packages = with pkgs; [ go sway niri hyprland mutter foot dbus ];
          env = { CGO_ENABLED = "0"; NIRIBAN_MESA = "${pkgs.mesa}"; NIRIBAN_DBUS = "${pkgs.dbus}"; };
        };
      });

      nixosModules.default = import ./nix/nixos-module.nix;
      homeManagerModules.default = import ./nix/hm-module.nix self;
    };
}
