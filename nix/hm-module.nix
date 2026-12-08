# User side: the daemon as a systemd user service plus shell hooks.
self:
{ config, lib, pkgs, ... }:
let
  cfg = config.services.niriban;
  exe = lib.getExe cfg.package;
in {
  options.services.niriban = {
    enable = lib.mkEnableOption "niriban work tracker daemon";
    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
    };
    daemon = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Run the daemon (false for the agent user, which only needs hooks).";
    };
    shellHooks = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Install bash/zsh/fish hooks for whichever shells home-manager manages.";
    };
    settings = lib.mkOption {
      type = (pkgs.formats.toml { }).type;
      default = { };
      description = "Contents of ~/.config/niriban/config.toml.";
    };
    shell = {
      enable = lib.mkEnableOption "the niriban Quickshell desktop shell (bar, sidebar, lock screen, notifications)";
      package = lib.mkOption {
        type = lib.types.package;
        default = self.packages.${pkgs.stdenv.hostPlatform.system}.niriban-shell;
      };
    };
  };

  config = lib.mkIf cfg.enable {
    home.packages = [ cfg.package ] ++ lib.optionals cfg.shell.enable ([ cfg.shell.package ] ++ cfg.shell.package.fonts);
    fonts.fontconfig.enable = lib.mkIf cfg.shell.enable true;

    # Preferences live in ~/.config/niriban/shell.json, which the shell writes itself.
    systemd.user.services.niriban-shell = lib.mkIf cfg.shell.enable {
      Unit = {
        Description = "niriban desktop shell";
        PartOf = [ "graphical-session.target" ];
        After = [ "graphical-session.target" ];
      };
      Service = {
        ExecStart = lib.getExe cfg.shell.package;
        Restart = "on-failure";
        RestartSec = 2;
      };
      Install.WantedBy = [ "graphical-session.target" ];
    };

    xdg.configFile."niriban/config.toml" = lib.mkIf (cfg.settings != { }) {
      source = (pkgs.formats.toml { }).generate "niriban-config.toml" cfg.settings;
    };

    systemd.user.services.niriban = lib.mkIf cfg.daemon {
      Unit = {
        Description = "niriban work tracker";
        PartOf = [ "graphical-session.target" ];
        After = [ "graphical-session.target" ];
      };
      Service = {
        ExecStart = "${exe} daemon";
        Restart = "on-failure";
        RestartSec = 5;
      };
      Install.WantedBy = [ "graphical-session.target" ];
    };

    programs.bash.initExtra = lib.mkIf cfg.shellHooks ''eval "$(${exe} shell-init bash)"'';
    programs.zsh.initContent = lib.mkIf cfg.shellHooks ''eval "$(${exe} shell-init zsh)"'';
    programs.fish.interactiveShellInit = lib.mkIf cfg.shellHooks "${exe} shell-init fish | source";
  };
}
