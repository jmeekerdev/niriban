import Quickshell
import Quickshell.Wayland
import Quickshell.Services.Pam
import QtQuick
import qs.services
import "../../lib/lock.mjs" as L

// Session lock (ext-session-lock): every monitor gets a surface; one shared password entry checked with PAM.
Scope {
    id: root

    property string password: ""
    property bool busy: false
    property string error: ""
    property int failures: 0
    // What niriban was crediting when the screen locked; locked time is away, so it stays paused until unlock.
    property var paused: null
    signal failed()

    function freeze() {
        const maxAge = Math.max(Settings.s.lockAfterMin, 5) * 60 + 120;
        paused = L.snapshot(Niriban.current, Niriban.currentSec, Niriban.last, Date.now(), maxAge);
    }
    Connections {
        target: Session
        function onLockedChanged() { if (Session.locked) root.freeze(); }
    }
    Component.onCompleted: if (Session.locked) freeze()

    function submit() {
        if (busy || password === "") return;
        busy = true;
        error = "";
        pam.start();
    }

    PamContext {
        id: pam
        config: Settings.s.pamConfig
        onPamMessage: {
            if (responseRequired) respond(root.password);
            else if (messageIsError) root.error = message;
        }
        onCompleted: result => {
            root.busy = false;
            root.password = "";
            if (result === PamResult.Success) {
                root.failures = 0;
                Session.locked = false;
            } else {
                root.failures++;
                root.error = result === PamResult.MaxTries ? "Too many attempts, wait a moment" : "That's not it. Try again";
                root.failed();
            }
        }
        onError: err => {
            root.busy = false;
            root.password = "";
            root.error = "Authentication is unavailable (" + PamError.toString(err) + ")";
        }
    }

    WlSessionLock {
        id: lock
        locked: Session.locked
        onLockedChanged: if (!locked) { root.password = ""; root.error = ""; }
        onSecureChanged: Session.secure = secure

        // A crashed shell can still hold the lock while it dumps core, so the compositor refuses ours: ask again.
        property Timer retry: Timer {
            interval: 2000
            repeat: true
            running: Session.locked && !lock.secure
            onTriggered: {
                lock.locked = false;
                lock.locked = Qt.binding(() => Session.locked);
            }
        }

        WlSessionLockSurface {
            id: surface
            color: Theme.bg
            LockSurface {
                anchors.fill: parent
                lock: root
                screen: surface.screen
            }
        }
    }
}
