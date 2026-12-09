pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick
import "../lib/worklog.mjs" as W
import "../lib/jira.mjs" as J

// Jira worklogs through `niriban worklog`: a day's time per ticket, edited in the sidebar, then posted.
Singleton {
    id: root

    property string day: "today"
    property var review: null
    property var rows: []        // edited in place; bump revision after each change
    property int revision: 0
    property bool dirty: false
    readonly property bool loading: draft.running
    readonly property bool posting: poster.running
    property string error: ""
    property string message: ""
    readonly property int pendingCount: { revision; return W.pending(rows).length; }

    function load() {
        if (!Jira.enabled || poster.running) return;
        error = "";
        draft.running = false;
        draft.command = [Niriban.bin].concat(W.draftArgs(day));
        draft.running = true;
    }

    // reload refreshes the draft unless it holds unposted edits.
    function reload() { if (review && !dirty) load(); }

    function setDay(d) {
        if (d === day) return;
        day = d;
        review = null;
        rows = [];
        dirty = false;
        message = "";
        load();
    }

    function edit(i, change) {
        Object.assign(rows[i], change);
        dirty = true;
        revision++;
    }

    function post() {
        if (!review || pendingCount === 0 || poster.running) return;
        error = "";
        message = "";
        poster.input = W.payload(review.date, rows);
        poster.stdinEnabled = true;
        poster.running = true;
    }

    Process {
        id: draft
        stdout: StdioCollector {
            onStreamFinished: {
                const r = J.parseJSON(text, null);
                if (!r) return;
                root.review = r;
                root.rows = W.toRows(r);
                root.dirty = false;
                root.revision++;
            }
        }
        stderr: StdioCollector { onStreamFinished: if (text.trim()) root.error = text.trim().replace(/^niriban: /, "") }
    }

    Process {
        id: poster
        property string input: ""
        command: [Niriban.bin, "worklog", "post"]
        onStarted: {
            write(input);
            stdinEnabled = false;   // closes stdin so post reads to the end
        }
        stdout: StdioCollector { onStreamFinished: if (text.trim()) root.message = W.resultText(J.parseJSON(text, [])) }
        stderr: StdioCollector {
            // Per-ticket failures come back in the results; show anything else.
            onStreamFinished: if (text.trim() && !/not posted/.test(text)) root.error = text.trim().replace(/^niriban: /, "")
        }
        onExited: {
            root.dirty = false;
            root.load();
        }
    }
}
