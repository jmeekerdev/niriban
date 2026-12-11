pragma Singleton
import Quickshell
import Quickshell.Io
import Quickshell.Wayland
import QtQuick
import "../lib/lock.mjs" as L

// Lock, suspend, logout, reboot, power off and shell restart; idle lock; logind Lock/Unlock/PrepareForSleep.
Singleton {
    id: root

    property bool locked: false
    property bool secure: false          // the compositor confirmed the lock (set by Lock)
    property bool caffeine: false
    readonly property string sessionId: Quickshell.env("XDG_SESSION_ID") ?? ""

    function lock() { locked = true; }
    readonly property string lockState: secure ? "secure" : locked ? "pending" : "unlocked"

    // A shell restarted after crashing while locked must lock again; niri stays locked without a locker.
    onLockedChanged: {
        lockMark.setText(locked ? "locked\n" : "");
        // logind's LockedHint lets the niriban daemon record the lock at once, not only after the idle timeout.
        if (!Quickshell.env("NIRIBAN_SHELL_NOLOGIND")) Quickshell.execDetached(L.lockedHint(sessionPath, locked));
    }
    FileView {
        id: lockMark
        path: (Quickshell.env("XDG_RUNTIME_DIR") ?? "/tmp") + "/niriban-shell-locked"
        blockLoading: true
        printErrors: false
        onLoaded: if (text().trim() === "locked") root.lock()
    }
    function suspend() {
        if (Settings.s.lockBeforeSuspend) lock();
        afterLock.command = ["systemctl", "suspend"];
        afterLock.restart();
    }
    function logout() { Niri.quit(); }
    function reboot() { Quickshell.execDetached(["systemctl", "reboot"]); }
    function poweroff() { Quickshell.execDetached(["systemctl", "poweroff"]); }
    function restartShell() { Quickshell.reload(true); }

    // Give the lock surfaces a moment to cover every screen before the machine sleeps.
    Timer {
        id: afterLock
        property var command: []
        interval: 600
        onTriggered: Quickshell.execDetached(command)
    }

    IdleMonitor {
        enabled: Settings.s.lockAfterMin > 0 && !root.locked
        timeout: Settings.s.lockAfterMin * 60
        respectInhibitors: true
        onIsIdleChanged: if (isIdle) root.lock()
    }
    IdleMonitor {
        enabled: Settings.s.suspendAfterMin > 0
        timeout: Settings.s.suspendAfterMin * 60
        respectInhibitors: true
        onIsIdleChanged: if (isIdle) root.suspend()
    }

    // D-Bus object paths escape a leading digit, so session "2" is ".../session/_32".
    function escapePath(id) {
        return id.split("").map((c, i) => /[A-Za-z_]/.test(c) || (i > 0 && /[0-9]/.test(c)) ? c : "_" + c.charCodeAt(0).toString(16)).join("");
    }
    readonly property string sessionPath: sessionId ? "/org/freedesktop/login1/session/" + escapePath(sessionId) : ""

    function onLogind(line) {
        const ours = !sessionPath || line.startsWith(sessionPath + ":") || line.includes("/session/auto:");
        if (line.includes("Session.Lock ()") && ours) lock();
        else if (line.includes("Session.Unlock ()") && ours) locked = false;
        else if (line.includes("Manager.PrepareForSleep (true") && Settings.s.lockBeforeSuspend) lock();
    }

    Process {
        id: logind
        running: true
        command: ["gdbus", "monitor", "--system", "--dest", "org.freedesktop.login1"]
        stdout: SplitParser { onRead: line => root.onLogind(line) }
        onExited: restartLogind.start()
    }
    Timer {
        id: restartLogind
        interval: 5000
        onTriggered: logind.running = true
    }
}
