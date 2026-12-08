{ lib, buildGoModule, bash, version ? "dev" }:

buildGoModule {
  pname = "niriban";
  inherit version;
  src = lib.fileset.toSource {
    root = ./..;
    fileset = lib.fileset.unions [ ../go.mod ../go.sum ../cmd ../internal ];
  };
  vendorHash = "sha256-+ctaKMBKcsA8t/v7zegNNqWskkEzCsE1HvbgD429xyQ=";
  subPackages = [ "cmd/niriban" ];
  env.CGO_ENABLED = 0;
  ldflags = [ "-s" "-w" "-X main.version=${version}" ];
  nativeCheckInputs = [ bash ];
  # subPackages would limit tests to cmd/; run the whole suite. Tests needing zsh, fish or script(1) skip themselves.
  checkPhase = ''
    runHook preCheck
    go test ./...
    runHook postCheck
  '';

  meta = {
    description = "Local-first work tracker for the Niri compositor";
    mainProgram = "niriban";
    platforms = lib.platforms.linux;
  };
}
