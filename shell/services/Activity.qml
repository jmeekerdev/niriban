pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick
import "../lib/activity.mjs" as A

// Each day's tracked time for the calendars: months on demand from `niriban month`, today from the live stream.
Singleton {
    id: root

    property var loaded: ({})           // "2026-12-01" → that day's totals
    readonly property var today: A.live(Niriban.state)
    readonly property var days: today ? Object.assign({}, loaded, { [today.day]: today }) : loaded
    property string queued: ""

    // load refreshes a YYYY-MM month; what is already shown stays until the new totals arrive.
    function load(month) {
        if (month > A.monthKey(new Date()) || (reader.running && reader.month === month)) return;
        queued = month;
        if (!reader.running) reader.next();
    }

    Process {
        id: reader
        property string month: ""
        function next() {
            month = root.queued;
            root.queued = "";
            command = [Niriban.bin, "month", "-json", month];
            running = true;
        }
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.loaded = Object.assign({}, root.loaded, A.byDay(JSON.parse(text)));
                } catch (e) {
                    console.warn("niriban: no activity for the calendar");
                }
            }
        }
        onExited: if (root.queued) next()
    }
}
