import Quickshell
import Quickshell.I3
import Quickshell.Io
import Quickshell.Wayland
import QtQuick
import "../../lib/wm.mjs" as W

// Wm backend for sway through Quickshell's i3 IPC module; titles come from the foreign-toplevel protocol.
Scope {
    id: root
    readonly property string focusedOutput: I3.focusedMonitor?.name ?? ""
    property string keyboard: ""

    function workspacesOn(output) {
        return W.fromSway(I3.workspaces.values.map(w => ({
            id: w.id, num: w.number, name: w.name, output: w.monitor?.name ?? "",
            active: w.active, focused: w.focused, urgent: w.urgent,
            representation: w.lastIpcObject.representation ?? null,
            floating: (w.lastIpcObject.floating_nodes ?? []).length,
        })), output);
    }

    function activeWindow(output) {
        const t = ToplevelManager.activeToplevel;
        return t && t.screens.some(s => s.name === output) ? { appId: t.appId, title: t.title } : null;
    }

    function focusWorkspace(ws) { I3.dispatch(`workspace "${ws.label.replace(/[\\"]/g, "\\$&")}"`); }
    function cycleWorkspace(delta) { I3.dispatch(delta > 0 ? "workspace next_on_output" : "workspace prev_on_output"); }
    function quit() { I3.dispatch("exit"); }

    // Workspace events don't cover windows opening or closing, which change the window counts.
    I3IpcListener {
        subscriptions: ["window", "input"]
        onIpcEvent: e => {
            if (e.type === "input") {
                const name = W.swayKeyboard(e.data);
                if (name) root.keyboard = name;
            } else {
                refresh.restart();
            }
        }
    }
    Timer {
        id: refresh
        interval: 50
        onTriggered: I3.refreshWorkspaces()
    }

    Process {
        running: true
        command: ["swaymsg", "-r", "-t", "get_inputs"]
        stdout: StdioCollector { onStreamFinished: root.keyboard = W.swayKeyboard(text) }
    }
}
