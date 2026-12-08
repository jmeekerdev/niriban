pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick
import "../lib/placement.mjs" as P

// Dock memory: records where windows and workspaces live for each set of monitors, and puts them back
// when that set returns (lib/placement.mjs plans the niri actions).
Singleton {
    id: root

    property var snaps: ({})          // signature → snapshot
    property string sig: ""
    property bool restoring: false
    property int rounds: 0
    property bool gained: false
    readonly property int known: Object.keys(snaps).length
    readonly property string instance: Niri.socketPath

    function forget() {
        snaps = {};
        save();
    }

    function save() {
        store.setText(JSON.stringify({ instance: instance, snaps: snaps }));
    }

    function record() {
        if (restoring || !sig) return;
        Niri.refreshOutputs(() => {
            if (P.signature(Niri.outputs) !== sig || restoring) return;
            const s = Object.assign({}, snaps);
            s[sig] = P.snapshot(Niri.state, Niri.outputs);
            snaps = s;
            save();
        });
    }

    Connections {
        target: Niri
        function onOutputsRefreshed() {
            const next = P.signature(Niri.outputs);
            if (!next) return;
            if (!root.sig) {
                root.sig = next;
                recordSoon.restart();
            } else if (next !== root.sig) {
                console.info("placement: monitors changed", JSON.stringify(root.sig), "→", JSON.stringify(next));
                root.gained = P.gainedOutputs(root.sig, next);
                root.sig = next;
                root.restoring = true;
                settle.restart();
            }
        }
        function onNiriEvent(e) {
            if (e.ConfigLoaded && Date.now() - Niri.connectedAt > 5000) {
                // The config now decides monitor layout; drop remembered positions.
                const s = {};
                for (const k in root.snaps) s[k] = Object.assign({}, root.snaps[k], { outputs: {} });
                root.snaps = s;
                root.save();
            }
            if (!root.restoring) recordSoon.restart();
        }
    }

    Timer { id: recordSoon; interval: 1500; onTriggered: root.record() }

    // Let niri finish its own shuffling, then restore what it didn't.
    Timer {
        id: settle
        interval: 2500
        onTriggered: Niri.refreshOutputs(() => {
            const snap = root.snaps[root.sig];
            if (!snap || !root.gained) {
                root.restoring = false;
                recordSoon.restart();
                return;
            }
            if (Settings.s.restoreOutputs) {
                for (const args of P.planOutputs(snap, Niri.outputs)) Quickshell.execDetached(["niri", "msg"].concat(args));
            }
            root.rounds = 0;
            windowRound.start();
        })
    }

    // A few rounds, since niri may renumber workspaces between moves.
    Timer {
        id: windowRound
        interval: 700
        onTriggered: {
            const snap = root.snaps[root.sig];
            const plan = Settings.s.restoreWindows && snap ? P.planWindows(snap, Niri.state, Niri.outputs) : [];
            if (plan.length) console.info("placement: restoring", plan.length, "moves");
            for (const a of plan) Niri.action(a);
            root.rounds++;
            if (plan.length && root.rounds < 3) {
                restart();
            } else {
                root.restoring = false;
                recordSoon.restart();
            }
        }
    }

    FileView {
        id: store
        path: Quickshell.statePath("placement.json")
        printErrors: false
        onLoaded: {
            try {
                const d = JSON.parse(text());
                const s = d.snaps ?? {};
                // Window and workspace ids only mean something within one niri session.
                if (d.instance !== root.instance) {
                    for (const k in s) s[k] = { outputs: s[k].outputs, workspaces: {}, windows: {}, active: [], focused: null };
                }
                root.snaps = s;
            } catch (e) {
                root.snaps = {};
            }
        }
    }
}
