import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.services
import qs.components
import "../../lib/worklog.mjs" as W
import "../../lib/format.mjs" as F

// A day's time per Jira ticket as worklogs: adjust the time and comment, pick which to send, and log them.
Card {
    id: root
    title: "Worklog"
    visible: Jira.enabled
    readonly property var notes: ({ new: "not logged yet", changed: "will update", remove: "will remove", logged: "logged", empty: "too short to log", error: "" })

    headerExtra: [
        IconButton { icon: "refresh"; tip: "Reload, dropping edits"; visible: Worklog.review !== null; onClicked: { Worklog.dirty = false; Worklog.load(); } }
    ]

    Segmented {
        Layout.fillWidth: true
        implicitHeight: Theme.px(30)
        options: [{ key: "today", label: "Today" }, { key: "yesterday", label: "Yesterday" }]
        current: Worklog.day
        onPicked: k => Worklog.setDay(k)
    }

    IconButton {
        visible: Worklog.review === null && !Worklog.loading
        icon: "list"
        label: "Review " + Worklog.day + "'s worklogs"
        onClicked: Worklog.load()
    }
    Txt { visible: Worklog.loading && Worklog.review === null; text: "Loading…"; color: Theme.muted; font.pixelSize: Theme.fontXs }
    Txt {
        Layout.fillWidth: true
        visible: text !== ""
        text: Worklog.error
        color: Theme.bad
        font.pixelSize: Theme.fontXs
        wrapMode: Text.Wrap
    }
    Txt {
        visible: Worklog.review !== null && Worklog.rows.length === 0
        text: "No time on tickets"
        color: Theme.muted
        font.pixelSize: Theme.fontXs
    }

    Repeater {
        model: Worklog.rows.length
        ColumnLayout {
            id: entry
            required property int index
            readonly property var row: { Worklog.revision; return Worklog.rows[index]; }
            readonly property string status: { Worklog.revision; return row ? W.status(row) : "empty"; }
            readonly property bool changes: status === "new" || status === "changed" || status === "remove"
            Layout.fillWidth: true
            spacing: Theme.px(4)

            RowLayout {
                Layout.fillWidth: true
                spacing: Theme.px(6)
                Toggle {
                    checked: entry.row?.include && entry.changes
                    opacity: entry.changes ? 1 : 0.35
                    onToggled: v => { if (entry.changes) Worklog.edit(entry.index, { include: v }); }
                }
                Chip { text: entry.row?.key ?? ""; tone: entry.status === "error" ? Theme.bad : Theme.accent2; mono: true; implicitHeight: Theme.px(20) }
                Txt { Layout.fillWidth: true; text: entry.row?.summary ?? ""; font.pixelSize: Theme.fontSm; elide: Text.ElideRight }
                IconButton { icon: "chev-l"; iconSize: Theme.px(14); implicitHeight: Theme.px(24); onClicked: entry.step(-1) }
                Txt {
                    Layout.preferredWidth: Theme.px(52)
                    horizontalAlignment: Text.AlignHCenter
                    text: F.dur(entry.row?.seconds ?? 0)
                    font.weight: Font.DemiBold
                    font.pixelSize: Theme.fontSm
                    font.features: { "tnum": 1 }
                }
                IconButton { icon: "chev-r"; iconSize: Theme.px(14); implicitHeight: Theme.px(24); onClicked: entry.step(1) }
            }
            TextField {
                Layout.fillWidth: true
                visible: entry.status !== "error"
                text: entry.row?.comment ?? ""
                placeholderText: "Comment (optional)"
                leftPadding: Theme.px(10)
                rightPadding: Theme.px(10)
                color: Theme.text
                placeholderTextColor: Theme.muted
                font.family: Theme.font
                font.pixelSize: Theme.fontXs
                background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: parent.activeFocus ? Theme.accent : Theme.line }
                onTextEdited: Worklog.edit(entry.index, { comment: text, include: true })
            }
            Txt {
                Layout.fillWidth: true
                text: entry.detail()
                color: entry.status === "error" ? Theme.bad : Theme.muted
                font.pixelSize: Theme.fontXs
                wrapMode: Text.Wrap
            }

            function step(dir) {
                Worklog.edit(index, { seconds: W.adjust(row.seconds, dir, Worklog.review?.step_sec ?? 0), include: true });
            }
            function detail() {
                if (!row) return "";
                if (status === "error") return row.error;
                const parts = ["measured " + F.dur(row.measured_sec)];
                if (row.logged) parts.push("in Jira " + F.dur(row.logged.seconds));
                if (row.other_sec) parts.push(F.dur(row.other_sec) + " logged by hand");
                parts.push(root.notes[status]);
                return parts.join(" · ");
            }
        }
    }

    RowLayout {
        Layout.fillWidth: true
        visible: Worklog.review !== null && Worklog.rows.length > 0
        Txt {
            Layout.fillWidth: true
            text: (Worklog.review?.unticketed_sec ?? 0) > 0 ? F.dur(Worklog.review.unticketed_sec) + " not on a ticket" : ""
            color: Theme.muted
            font.pixelSize: Theme.fontXs
        }
        IconButton {
            active: Worklog.pendingCount > 0 && !Worklog.posting
            opacity: active ? 1 : 0.5
            icon: "check"
            label: Worklog.posting ? "Logging…" : Worklog.pendingCount > 0 ? "Log " + Worklog.pendingCount + " to Jira" : "Up to date"
            onClicked: Worklog.post()
        }
    }
    Txt {
        Layout.fillWidth: true
        visible: text !== ""
        text: Worklog.message
        color: Theme.subtext
        font.pixelSize: Theme.fontXs
        wrapMode: Text.Wrap
    }
}
