pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick
import "../lib/jira.mjs" as J

// Jira through `niriban jira …`: your tickets, search, create, and a workspace per ticket.
Singleton {
    id: root

    property bool enabled: false
    property string configProject: ""
    readonly property string project: J.project(Settings.s.jiraProject, configProject)

    property string query: ""
    property var issues: []
    property bool loading: false
    property string error: ""
    property bool busy: action.running
    property var then: null   // what to do with the new ticket: { open, track } (see followUps)

    function refresh() { search(query); }

    function search(q) {
        query = q;
        if (!enabled) return;
        loading = true;
        lookup.running = false;
        lookup.command = [Niriban.bin].concat(J.searchArgs(q));
        lookup.running = true;
    }

    // create files a ticket in the default project; next says whether to open its workspace or track it.
    function create(summary, next) {
        then = next ?? null;
        run(J.createArgs(summary, project));
    }

    function open(key) { run(["jira", "open", "--", key]); }

    function run(args) {
        error = "";
        action.command = [Niriban.bin].concat(args);
        action.running = true;
    }

    Process {
        id: status
        command: [Niriban.bin, "jira", "status"]
        running: true
        stdout: StdioCollector {
            onStreamFinished: {
                const s = J.parseJSON(text, {});
                root.enabled = !!s.enabled;
                root.configProject = s.default_project ?? "";
                if (root.enabled) root.refresh();
            }
        }
    }

    Process {
        id: lookup
        stdout: StdioCollector { onStreamFinished: root.issues = J.parseJSON(text, []) }
        stderr: StdioCollector { onStreamFinished: if (text.trim()) root.error = text.trim().replace(/^niriban: /, "") }
        onExited: code => {
            root.loading = false;
            if (code === 0) root.error = "";
        }
    }

    Process {
        id: action
        stdout: StdioCollector {
            onStreamFinished: {
                const made = J.parseJSON(text, null);
                if (made?.key) {
                    for (const args of J.followUps(root.then, made)) {
                        if (args[0] === "track") Niriban.track(args.slice(1));
                        else Qt.callLater(() => root.run(args));
                    }
                    root.refresh();
                }
                root.then = null;
            }
        }
        stderr: StdioCollector { onStreamFinished: if (text.trim()) root.error = text.trim().replace(/^niriban: /, "") }
    }
}
