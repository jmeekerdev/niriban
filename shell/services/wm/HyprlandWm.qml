import Quickshell
import Quickshell.Hyprland
import Quickshell.Io
import QtQuick
import "../../lib/wm.mjs" as W

// Wm backend for Hyprland through Quickshell's Hyprland IPC module (legacy and Lua dispatch).
Scope {
    id: root
    readonly property string focusedOutput: Hyprland.focusedMonitor?.name ?? ""
    property string keyboard: ""

    function workspacesOn(output) {
        return W.fromHyprland(Hyprland.workspaces.values.map(w => ({
            id: w.id, name: w.name, output: w.monitor?.name ?? "",
            active: w.active, focused: w.focused, urgent: w.urgent, windows: w.toplevels.values.length,
        })), output);
    }

    function activeWindow(output) {
        const ws = Hyprland.monitors.values.find(m => m.name === output)?.activeWorkspace;
        return ws ? W.hyprActiveWindow(ws.toplevels.values) : null;
    }

    function focusWorkspace(ws) { Hyprland.workspaces.values.find(w => w.name === ws.key)?.activate(); }
    function cycleWorkspace(delta) { Hyprland.dispatch(W.hyprCommand(Hyprland.usingLua, "cycle", delta)); }
    function quit() { Hyprland.dispatch(W.hyprCommand(Hyprland.usingLua, "exit")); }

    Connections {
        target: Hyprland
        function onRawEvent(e) {
            if (e.name === "activelayout") root.keyboard = W.hyprKeyboard(e.data);
            // Focus history drives the title shown per monitor; titles and focus don't refresh it otherwise.
            if (e.name === "activewindowv2" || e.name === "windowtitlev2") refresh.restart();
        }
    }
    Timer {
        id: refresh
        interval: 50
        onTriggered: Hyprland.refreshToplevels()
    }

    Process {
        running: true
        command: ["hyprctl", "-j", "devices"]
        stdout: StdioCollector { onStreamFinished: root.keyboard = W.hyprKeyboard(text) }
    }
}
