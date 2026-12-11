pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick
import "../lib/nudge.mjs" as N

// niriban's live state stream (state.sock) plus on-demand timeline segments from the CLI.
Singleton {
    id: root

    readonly property string runtimeDir: Quickshell.env("XDG_RUNTIME_DIR") ?? "/tmp"
    readonly property string socketPath: runtimeDir + "/niriban/state.sock"
    readonly property string bin: Quickshell.env("NIRIBAN_BIN") || "niriban"

    property bool connected: stream.connected
    property var state: null
    property double receivedAt: 0

    readonly property var current: state?.current ?? null
    readonly property var today: state?.today ?? ({ tracked_sec: 0, meeting_sec: 0, contexts: [], tasks: [] })
    readonly property bool away: connected && state !== null && current === null

    // Seconds ticking locally between stream messages, so timers move every second.
    property double now: Date.now()
    readonly property real drift: current ? Math.max(0, (now - receivedAt) / 1000) : 0
    readonly property int currentSec: current ? current.sec + drift : 0
    readonly property int trackedSec: today.tracked_sec + drift
    // The item credited just before the latest update, so the lock can show it even if idle ended it first.
    property var last: null

    property var segments: []
    property bool loadingSegments: false

    Timer {
        interval: 1000
        running: root.current !== null
        repeat: true
        onTriggered: root.now = Date.now()
    }

    Socket {
        id: stream
        path: root.socketPath
        connected: true
        onConnectionStateChanged: {
            if (!connected) {
                retry.start();
                return;
            }
            // Tells the daemon a shell is attached, so the web UI leaves prompts and reminders to it.
            write("hello shell\n");
            flush();
        }
        onError: retry.start()
        parser: SplitParser {
            onRead: line => {
                try {
                    const next = JSON.parse(line);
                    if (root.current) root.last = Object.assign({}, root.current, { sec: root.currentSec, at: root.now });
                    root.state = next;
                    root.receivedAt = Date.now();
                    root.now = root.receivedAt;
                } catch (e) {
                    console.warn("niriban: bad state line");
                }
            }
        }
    }

    Timer {
        id: retry
        interval: 3000
        onTriggered: stream.connected = true
    }

    function loadSegments() {
        if (timeline.running) return;
        loadingSegments = true;
        timeline.running = true;
    }

    Process {
        id: timeline
        command: [root.bin, "timeline", "-json"]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.segments = JSON.parse(text);
                } catch (e) {
                    root.segments = [];
                }
                root.loadingSegments = false;
            }
        }
        onExited: code => {
            if (code !== 0) root.loadingSegments = false;
        }
    }

    // Manual tracking: `niriban track …`; errors show in the form, the timeline reloads once the daemon has stored it.
    property string trackError: ""
    property bool trackOpen: false

    function track(args) {
        trackError = "";
        tracker.command = [root.bin, "track"].concat(args);
        tracker.running = true;
    }

    Process {
        id: tracker
        stderr: StdioCollector { onStreamFinished: root.trackError = text.trim().replace(/^niriban: /, "") }
        onExited: code => {
            if (code === 0) {
                root.trackError = "";
                reload.restart();
            }
        }
    }

    Timer { id: reload; interval: 1500; onTriggered: root.loadSegments() }

    // Prompts (see package nudge); answered ones hide at once, before the stream drops them.
    readonly property var prompts: (state?.prompts ?? []).filter(p => !answered.includes(p.id))
    property var answered: []

    // answer sends a choice from the prompt, first opening the web view it names (the review, the day, the board).
    // note and min (of full minutes) carry an absence's title and the part of it to log.
    function answer(id, choice, note, min, full) {
        answered = answered.concat([id]);
        if (choice.open)
            run(["web", "-open", "-view", choice.open]);
        run(N.answerArgs(id, choice.id, note ?? "", min ?? 0, full ?? 0));
    }

    // run starts a fire-and-forget niriban command; each gets its own process so none is dropped.
    function run(args) {
        const p = runner.createObject(root, { command: [root.bin].concat(args) });
        p.exited.connect(() => p.destroy());
        p.running = true;
    }

    Component {
        id: runner
        Process {}
    }

    function openToday() { Ui.toggleDrawer("today"); }
}
