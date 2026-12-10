import Quickshell
import Quickshell.Wayland
import Quickshell.Services.Pam
import QtQuick
import qs.services

// Session lock (ext-session-lock): every monitor gets a surface; one shared password entry checked with PAM.
Scope {
    id: root

    property string password: ""
    property bool busy: false
    property string error: ""
    property int failures: 0
    signal failed()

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
