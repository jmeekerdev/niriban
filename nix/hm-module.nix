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
  };

  config = lib.mkIf cfg.enable {
    home.packages = [ cfg.package ] ++ lib.optional cfg.daemon pkgs.swayidle;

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
        Environment = [ "PATH=${lib.makeBinPath [ pkgs.swayidle cfg.package ]}" ];
      };
      Install.WantedBy = [ "graphical-session.target" ];
    };

    programs.bash.initExtra = lib.mkIf cfg.shellHooks ''eval "$(${exe} shell-init bash)"'';
    programs.zsh.initContent = lib.mkIf cfg.shellHooks ''eval "$(${exe} shell-init zsh)"'';
    programs.fish.interactiveShellInit = lib.mkIf cfg.shellHooks "${exe} shell-init fish | source";
  };
}
