pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick
import "../lib/niri.mjs" as N

// Niri over its IPC socket: one connection streams events into a reducer, another carries requests.
Singleton {
    id: root

    readonly property string socketPath: Quickshell.env("NIRI_SOCKET") ?? ""
    readonly property bool available: socketPath !== ""
    property bool connected: events.connected
    property var state: N.emptyState()
    property var outputs: ({})
    property double connectedAt: 0

    readonly property string focusedOutput: N.focusedOutput(state)
    readonly property var focusedWindow: N.focusedWindow(state)

    signal niriEvent(var event)
    signal outputsRefreshed()

    function workspacesOn(output) { return N.workspacesOn(state, output); }
    function windowsOn(workspaceId) { return N.windowsOn(state, workspaceId); }

    // request sends one IPC request; callback gets the parsed reply.
    property var pending: []
    function request(req, callback) {
        pending.push(callback ?? null);
        const line = JSON.stringify(req) + "\n";
        if (requests.connected) {
            requests.write(line);
            requests.flush();
        } else {
            queued.push(line);
            requests.connected = true;
        }
    }
    property var queued: []

    function action(a, callback) { request({ Action: a }, callback); }
    function focusWorkspace(id) { action({ FocusWorkspace: { reference: { Id: id } } }); }
    function focusWindow(id) { action({ FocusWindow: { id: id } }); }
    function quit() { action({ Quit: { skip_confirmation: true } }); }
    function toggleOverview() { action({ ToggleOverview: {} }); }

    function refreshOutputs(callback) {
        request("Outputs", reply => {
            if (reply?.Ok?.Outputs) {
                root.outputs = reply.Ok.Outputs;
                root.outputsRefreshed();
            }
            if (callback) callback();
        });
    }

    Socket {
        id: events
        path: root.socketPath
        connected: root.available
        onConnectionStateChanged: {
            if (connected) {
                root.connectedAt = Date.now();
                write('"EventStream"\n');
                flush();
                root.refreshOutputs();
            } else if (root.available) {
                reconnect.start();
            }
        }
        parser: SplitParser {
            onRead: line => root.handle(line)
        }
    }

    Socket {
        id: requests
        path: root.socketPath
        onConnectionStateChanged: {
            if (connected) {
                for (const line of root.queued) write(line);
                root.queued = [];
                flush();
            } else {
                // Replies for requests in flight are lost with the connection.
                for (const cb of root.pending) if (cb) cb(null);
                root.pending = [];
            }
        }
        parser: SplitParser {
            onRead: line => {
                const cb = root.pending.shift();
                if (cb) cb(JSON.parse(line));
            }
        }
    }

    Timer {
        id: reconnect
        interval: 2000
        onTriggered: events.connected = true
    }

    // Monitors come and go without a dedicated event; re-read outputs when workspaces or screens change.
    Timer {
        id: outputsDebounce
        interval: 150
        onTriggered: root.refreshOutputs()
    }
    Connections {
        target: Quickshell
        function onScreensChanged() { outputsDebounce.restart(); }
    }

    function handle(line) {
        let msg;
        try {
            msg = JSON.parse(line);
        } catch (e) {
            console.warn("niri: bad event", line);
            return;
        }
        if (msg.Ok !== undefined || msg.Err !== undefined) return;
        state = N.reduce(state, msg);
        if (msg.WorkspacesChanged) outputsDebounce.restart();
        niriEvent(msg);
    }
}
