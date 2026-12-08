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
        niriban = pkgs.callPackage ./nix/package.nix { version = self.shortRev or "dirty"; };
        default = niriban;
      });

      checks = forAll (pkgs: {
        package = self.packages.${pkgs.system}.niriban;
        extension = pkgs.runCommand "niriban-extension-tests" { nativeBuildInputs = [ pkgs.nodejs ]; } ''
          cp -r ${./extension} ext && cd ext
          node --test lib.test.mjs media.test.mjs
          for f in background.js content.js options.js media.js relay.js; do node --check "$f"; done
          touch $out
        '';
      });

      devShells = forAll (pkgs: {
        default = pkgs.mkShell {
          packages = with pkgs; [ go gopls gotools sqlite wayland-utils swayidle fuzzel mako libnotify nodejs chromium zsh fish ];
          env.CGO_ENABLED = "0";
        };
      });

      nixosModules.default = import ./nix/nixos-module.nix;
      homeManagerModules.default = import ./nix/hm-module.nix self;
    };
}
