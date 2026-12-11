# The Quickshell desktop shell: QML under share/, plus a `niriban-shell` wrapper with its runtime tools.
{ lib, stdenvNoCC, makeWrapper, quickshell, brightnessctl, glib, niriban, inter, jetbrains-mono }:

stdenvNoCC.mkDerivation {
  pname = "niriban-shell";
  inherit (niriban) version;
  src = lib.fileset.toSource {
    root = ../shell;
    fileset = lib.fileset.unions [ ../shell/shell.qml ../shell/lib ../shell/services ../shell/components ../shell/modules ];
  };
  nativeBuildInputs = [ makeWrapper ];
  installPhase = ''
    runHook preInstall
    mkdir -p $out/share/niriban
    cp -r . $out/share/niriban/shell
    makeWrapper ${lib.getExe' quickshell "qs"} $out/bin/niriban-shell \
      --add-flags "-p $out/share/niriban/shell" \
      --prefix PATH : ${lib.makeBinPath [ brightnessctl glib niriban ]} \
      --set-default NIRIBAN_BIN ${lib.getExe niriban}
    runHook postInstall
  '';
  passthru.fonts = [ inter jetbrains-mono ];

  meta = {
    description = "Quickshell desktop shell for niri, sway and Hyprland built around niriban";
    mainProgram = "niriban-shell";
    license = lib.licenses.mit;
    platforms = lib.platforms.linux;
  };
}
