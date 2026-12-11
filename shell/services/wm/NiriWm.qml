import Quickshell
import QtQuick
import qs.services
import "../../lib/wm.mjs" as W

// Wm backend over the Niri service's event-stream state.
Scope {
    readonly property string focusedOutput: Niri.focusedOutput
    readonly property string keyboard: Niri.state.keyboard

    function workspacesOn(output) { return W.fromNiri(Niri.state, output); }
    function activeWindow(output) { return W.niriActiveWindow(Niri.state, output); }
    function focusWorkspace(ws) { Niri.focusWorkspace(ws.key); }
    function cycleWorkspace(delta) { Niri.action(delta > 0 ? { FocusWorkspaceDown: {} } : { FocusWorkspaceUp: {} }); }
    function quit() { Niri.quit(); }
}
