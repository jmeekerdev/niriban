pragma Singleton
import Quickshell
import Quickshell.Services.Notifications
import QtQuick

// Notification server plus shell-made notices (reminders); keeps popups and a history list.
Singleton {
    id: root

    property var popups: []
    property var history: []
    property int unread: 0
    readonly property bool dnd: Settings.s.dnd
    property int seq: 0

    // Off when another daemon (mako, dunst, …) should own org.freedesktop.Notifications.
    LazyLoader {
        active: Settings.ready && Settings.s.notificationServer
        NotificationServer {
            keepOnReload: true
            persistenceSupported: true
            bodySupported: true
            bodyMarkupSupported: true
            bodyHyperlinksSupported: true
            actionsSupported: true
            imageSupported: true
            onNotification: n => {
                n.tracked = true;
                root.add(root.wrap(n));
            }
        }
    }

    // wrap gives server notifications and local notices one shape for the UI.
    function wrap(n) {
        const e = {
            key: ++seq, n: n, local: false, time: new Date(),
            appName: n.appName, appIcon: n.appIcon, image: n.image, summary: n.summary, body: n.body,
            urgency: n.urgency, critical: n.urgency === NotificationUrgency.Critical, kind: "",
            actions: Array.from(n.actions ?? []).map(a => ({ text: a.text, run: () => a.invoke() })),
            timeout: n.expireTimeout > 0 ? n.expireTimeout : n.urgency === NotificationUrgency.Critical ? 0 : 6000,
        };
        n.closed.connect(() => root.forget(e.key));
        return e;
    }

    // notify shows a shell notice, e.g. a reminder; actions are [{text, run}].
    function notify(summary, body, opts) {
        const o = opts ?? {};
        add({
            key: ++seq, n: null, local: true, time: new Date(), appName: "niriban", appIcon: "", image: "",
            summary: summary, body: body ?? "", urgency: 1, critical: false, kind: o.kind ?? "notice",
            icon: o.icon ?? "bell", actions: o.actions ?? [], timeout: o.timeout ?? 12000,
        });
    }

    function add(e) {
        history = [e, ...history].slice(0, 100);
        unread++;
        if (!dnd || e.critical) popups = [...popups, e].slice(-5);
    }

    function dismissPopup(key) { popups = popups.filter(p => p.key !== key); }

    function forget(key) {
        popups = popups.filter(p => p.key !== key);
        history = history.filter(p => p.key !== key);
    }

    function close(e) {
        if (e.n) e.n.dismiss();
        forget(e.key);
    }

    function clearAll() {
        for (const e of history) if (e.n) e.n.dismiss();
        history = [];
        popups = [];
        unread = 0;
    }

    function markRead() { unread = 0; }
}
