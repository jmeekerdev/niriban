pragma Singleton
import Quickshell
import QtQuick
import "../lib/wm.mjs" as W

// The running compositor behind one interface; only the detected backend is loaded, so others never connect.
Singleton {
    id: root

    readonly property string kind: W.detect(k => Quickshell.env(k))
    readonly property var impl: backend.item
    readonly property bool available: impl !== null
    readonly property string focusedOutput: impl?.focusedOutput ?? ""
    readonly property string keyboard: impl?.keyboard ?? ""

    // Workspaces of one monitor as {key, idx, label, active, focused, urgent, windows}, minus a trailing empty one.
    function workspacesOn(output) { return impl ? W.shown(impl.workspacesOn(output)) : []; }
    function activeWindow(output) { return impl ? impl.activeWindow(output) : null; }
    function focusWorkspace(ws) { if (impl) impl.focusWorkspace(ws); }
    function cycleWorkspace(delta) { if (impl) impl.cycleWorkspace(delta); }
    function quit() { if (impl) impl.quit(); }

    readonly property var backends: ({ niri: "wm/NiriWm.qml", sway: "wm/SwayWm.qml", hyprland: "wm/HyprlandWm.qml" })
    LazyLoader {
        id: backend
        active: root.kind !== ""
        source: root.kind ? Qt.resolvedUrl(root.backends[root.kind]) : ""
    }
}
