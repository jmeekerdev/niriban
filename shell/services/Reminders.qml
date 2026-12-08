pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick
import "../lib/reminders.mjs" as R

// Evaluates reminder rules (lib/reminders.mjs) against niriban's state twice a minute and raises notices.
Singleton {
    id: root

    property var mem: ({})
    readonly property var config: ({
        breakAfterMin: Settings.s.breakAfterMin,
        breakRepeatMin: Settings.s.breakRepeatMin,
        awayResetMin: Settings.s.awayResetMin,
        unassignedAfterMin: Settings.s.unassignedAfterMin,
        timed: Settings.s.timedReminders,
    })

    // Upcoming timed reminders today, for the drawer.
    readonly property var upcoming: R.upcoming(clock.date, Settings.s.timedReminders)

    SystemClock { id: clock; precision: SystemClock.Minutes }

    function tick() {
        const r = R.evaluate(new Date(), Niriban.connected ? Niriban.state : null, config, mem);
        mem = r.mem;
        store.setText(JSON.stringify(mem));
        for (const f of r.fire) {
            const actions = [{ text: "Dismiss", run: () => {} }];
            if (f.action === "today") actions.unshift({ text: "Open Today", run: () => Ui.toggleDrawer("today") });
            if (f.kind === "break") actions.unshift({ text: "Lock and step away", run: () => Session.lock() });
            Notifs.notify(f.title, f.body, { kind: f.kind, icon: f.kind === "break" ? "coffee" : f.kind === "timed" ? "clock" : "target", actions: actions, timeout: 20000 });
        }
    }

    Timer {
        interval: 30000
        running: store.loaded || store.failed
        repeat: true
        triggeredOnStart: true
        onTriggered: root.tick()
    }

    // Memory survives shell restarts so a reminder doesn't fire twice.
    FileView {
        id: store
        property bool failed: false
        path: Quickshell.statePath("reminders.json")
        printErrors: false
        onLoaded: { try { root.mem = JSON.parse(text()); } catch (e) { root.mem = {}; } }
        onLoadFailed: failed = true
    }
}
