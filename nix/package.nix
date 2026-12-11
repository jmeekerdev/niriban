{ lib, buildGoModule, bash, dbus, pipewire, version ? lib.fileContents ../VERSION }:

buildGoModule {
  pname = "niriban";
  inherit version;
  src = lib.fileset.toSource {
    root = ./..;
    fileset = lib.fileset.unions [ ../go.mod ../go.sum ../cmd ../internal ];
  };
  vendorHash = "sha256-5KJHrBEPWdtE3mv6eGtr28acM1yXDj7zYpz/8OKez6s=";
  subPackages = [ "cmd/niriban" ];
  env.CGO_ENABLED = 0;
  ldflags = [ "-s" "-w" "-X main.version=${version}"
    "-X github.com/jmeekerdev/niriban/internal/config.PwDump=${lib.getExe' pipewire "pw-dump"}" ];
  nativeCheckInputs = [ bash dbus ]; # dbus-daemon hosts a fake logind in tests
  # subPackages would limit tests to cmd/; run the whole suite. Tests needing zsh, fish or script(1) skip themselves.
  checkPhase = ''
    runHook preCheck
    go test ./...
    runHook postCheck
  '';

  meta = {
    description = "Local-first work tracker for niri, sway and Hyprland";
    mainProgram = "niriban";
    license = lib.licenses.mit;
    platforms = lib.platforms.linux;
  };
}
