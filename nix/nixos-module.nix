# System side: the shared ingest directory the sandbox/agent user writes to (replaces the one-time sudo step).
{ config, lib, ... }:
let cfg = config.services.niriban;
in {
  options.services.niriban = {
    enable = lib.mkEnableOption "niriban shared ingest directory";
    owner = lib.mkOption {
      type = lib.types.str;
      description = "User who runs the niriban daemon.";
    };
    agentUsers = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [ ];
      description = "Sandbox/agent users allowed to send shell, claude and sync events.";
    };
  };

  config = lib.mkIf cfg.enable {
    users.groups.niriban.members = cfg.agentUsers;
    systemd.tmpfiles.rules = [
      "d /var/lib/niriban        2710 ${cfg.owner} niriban -"
      "d /var/lib/niriban/outbox 2750 ${cfg.owner} niriban -"
    ];
  };
}
