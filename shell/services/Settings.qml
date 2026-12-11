pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick

// User preferences, persisted to ~/.config/niriban/shell.json and reloaded when the file changes.
Singleton {
    id: root

    readonly property string dir: (Quickshell.env("XDG_CONFIG_HOME") || Quickshell.env("HOME") + "/.config") + "/niriban"
    readonly property alias s: adapter
    // True once shell.json was read (or found missing), so defaults never act before the user's values.
    property bool ready: false

    FileView {
        id: file
        path: root.dir + "/shell.json"
        blockLoading: true
        watchChanges: true
        onFileChanged: reload()
        onAdapterUpdated: writeAdapter()
        onLoaded: root.ready = true
        onLoadFailed: err => {
            root.ready = true;
            if (err === FileViewError.FileNotFound) {
                mkdir.running = true;
            }
        }

        JsonAdapter {
            id: adapter
            // Look
            property string theme: "Nebula"
            property string fontFamily: "Inter"
            property string monoFamily: "JetBrains Mono"
            property real uiScale: 1.0
            property real opacity: 0.86        // panel translucency, 0.5–1
            property bool reduceMotion: false
            property bool wallpaperEnabled: true
            property string wallpaper: ""      // image path; empty draws the theme's gradient
            // Bar
            property string barPosition: "top" // top | bottom
            property bool barFloating: true
            property bool clock24: true
            property bool showSeconds: false
            property string timeFormat: ""     // Qt time pattern, e.g. "hh:mm"; empty follows clock24/showSeconds
            property string dateFormat: "short" // short | us | long | iso | off, or a Qt date pattern
            property int weekStart: 1          // 0 = Sunday, 1 = Monday
            property string jiraProject: ""    // project key for tickets made here; empty uses config.toml
            property int jiraRows: 5           // tickets listed in the drawer before "more"
            property bool jiraCollapsed: false
            property bool showWindowTitle: true
            property real dailyGoalHours: 6    // moved to the daemon's reminders.toml; read once to migrate
            // Session
            property int lockAfterMin: 10      // 0 disables idle lock
            property int suspendAfterMin: 0    // 0 disables idle suspend
            property bool lockBeforeSuspend: true
            property string pamConfig: "login"
            // Lock screen
            property bool lockSeconds: false
            property bool lockShowPaused: true  // what was being credited, frozen; off hides work details from passers-by
            property bool lockShowDay: true     // today's total and goal ring
            property bool lockShowUpcoming: true // next timed reminder and waiting check-ins
            property string drawerSide: "right"
            property var todayOrder: []        // sidebar card keys, as dragged; empty is the default order
            property var systemOrder: []
            property bool polkitAgent: true
            property bool notificationServer: true
            property bool dnd: false
            // Displays
            property bool restoreWindows: true
            property bool restoreOutputs: true
            // Reminders: moved to the daemon's reminders.toml (see services/Reminders.qml); read once to migrate
            property int breakAfterMin: 90
            property int breakRepeatMin: 20
            property int awayResetMin: 5
            property int unassignedAfterMin: 45
            property var timedReminders: []
        }
    }

    Process {
        id: mkdir
        command: ["mkdir", "-p", root.dir]
        onExited: file.writeAdapter()
    }
}
