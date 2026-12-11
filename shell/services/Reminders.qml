pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick
import "../lib/reminders.mjs" as R

// The daily goal and reminders the daemon owns (reminders.toml): shows what fires and edits the settings.
Singleton {
    id: root

    // A local edit shows at once, until the daemon's state carries it.
    property var pending: null
    readonly property var cfg: pending ?? Niriban.state?.reminders ?? R.defaults()
    readonly property real goalHours: cfg.goal_hours
    // Upcoming timed reminders today, for the drawer and the lock screen.
    readonly property var upcoming: Niriban.state?.upcoming ?? []

    property var seen: []
    property bool migrated: false

    // set changes some settings, e.g. set({ goal_hours: 7 }).
    function set(patch) {
        pending = Object.assign({}, cfg, patch);
        save(pending);
    }

    function save(s) {
        writer.queued = s;
        if (!writer.running) writer.next();
        settle.restart();
    }

    Connections {
        target: Niriban
        function onStateChanged() {
            const s = Niriban.state;
            if (root.pending && R.same(s?.reminders, root.pending)) root.pending = null;
            if (store.ready) root.show(s?.alerts);
        }
    }

    function show(alerts) {
        const fresh = R.fresh(alerts, seen);
        if (!fresh.length) return;
        seen = R.remember(seen, fresh.map(a => a.id));
        persist();
        for (const f of fresh) {
            const actions = [{ text: "Dismiss", run: () => {} }];
            if (f.action === "today") actions.unshift({ text: "Open Today", run: () => Ui.toggleDrawer("today") });
            if (f.kind === "break") actions.unshift({ text: "Lock and step away", run: () => Session.lock() });
            Notifs.notify(f.title, f.body, { kind: f.kind, icon: f.kind === "break" ? "coffee" : f.kind === "timed" ? "clock" : "target", actions: actions, timeout: 20000 });
        }
    }

    function persist() {
        store.setText(JSON.stringify({ seen: seen, migrated: migrated }));
    }

    // If the edit never comes back (daemon down, a bad value), show the daemon's settings again.
    Timer { id: settle; interval: 5000; onTriggered: root.pending = null }

    // Writes one at a time, so a quick run of edits lands in order and only the last one waits.
    Process {
        id: writer
        property var queued: null
        function next() {
            command = [Niriban.bin, "reminders", "set", JSON.stringify(queued)];
            queued = null;
            running = true;
        }
        stderr: StdioCollector { onStreamFinished: if (text.trim()) console.warn("niriban reminders:", text.trim()) }
        onExited: if (queued) next()
    }

    // Once: hand shell.json's old reminder settings to the daemon if it has none saved yet.
    Process {
        id: check
        command: [Niriban.bin, "reminders"]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    if (JSON.parse(text).saved === false) root.save(R.fromLegacy(Settings.s));
                    root.migrated = true;
                    root.persist();
                } catch (e) {}
            }
        }
    }

    // What was already shown survives shell restarts, so a reminder doesn't pop up twice.
    FileView {
        id: store
        property bool ready: false
        path: Quickshell.statePath("reminders.json")
        printErrors: false
        onLoaded: {
            try {
                const m = JSON.parse(text());
                root.seen = m.seen ?? [];
                root.migrated = !!m.migrated;
            } catch (e) {}
            ready = true;
        }
        onLoadFailed: ready = true
        onReadyChanged: {
            if (!ready) return;
            if (!root.migrated) check.running = true;
            root.show(Niriban.state?.alerts);
        }
    }
}
