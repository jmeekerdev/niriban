import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.services
import qs.components
import "../../lib/track.mjs" as T

// Credit time by hand: start a timer now, add an earlier span, or relabel/ignore a timeline segment.
ColumnLayout {
    id: root
    property var segment: null              // a `timeline -json` segment to edit, or null for new time
    readonly property bool editing: segment !== null
    property bool earlier: editing
    property string error: ""
    signal done()

    spacing: Theme.px(8)

    function field(t) { return t.trim(); }
    function submit(ignore) {
        const f = { label: field(label.text), task: field(task.text), meeting: meeting.checked, ignore: ignore };
        const ticket = newTicket.visible && newTicket.checked && !ignore;
        if (ticket && !f.label) return error = "Give the ticket a summary";
        if (!ignore && !f.label && !f.task) return error = "Give it a label or a task";
        if (earlier) {
            const day = editing ? new Date(segment.start) : new Date();
            f.from = T.resolveTime(from.text, segment?.start, day);
            f.to = T.resolveTime(to.text, segment?.end, day);
            if (!f.from || !f.to) return error = "Times look like 13:05 or 1:05 pm";
        }
        if (ticket) Jira.create(f.label, { track: f });   // tracked once Jira gives the ticket its key
        else Niriban.track(earlier ? T.addArgs(f) : T.startArgs(f));
        done();
    }

    Component.onCompleted: {
        const now = new Date();
        label.text = segment?.label ?? "";
        task.text = segment?.task ?? "";
        meeting.checked = !!segment?.meeting;
        from.text = T.hhmm(segment ? new Date(segment.start) : new Date(now - 30 * 60000));
        to.text = T.hhmm(segment ? new Date(segment.end) : now);
        label.forceActiveFocus();
    }

    Segmented {
        Layout.fillWidth: true
        visible: !root.editing
        options: [{ key: "now", label: "Start now", icon: "play" }, { key: "earlier", label: "Earlier", icon: "clock" }]
        current: root.earlier ? "earlier" : "now"
        onPicked: k => root.earlier = k === "earlier"
    }
    Input { id: label; Layout.fillWidth: true; placeholderText: "What are you doing?" }
    RowLayout {
        Layout.fillWidth: true
        spacing: Theme.px(8)
        Input { id: task; Layout.preferredWidth: Theme.px(120); placeholderText: "Task"; font.family: Theme.mono; enabled: !(newTicket.visible && newTicket.checked) }
        Item { Layout.fillWidth: true }
        Txt { text: "Meeting"; font.pixelSize: Theme.fontSm; color: Theme.subtext }
        Toggle { id: meeting; onToggled: v => checked = v }
    }
    RowLayout {
        Layout.fillWidth: true
        visible: Jira.enabled && !root.editing && task.text.trim() === ""
        spacing: Theme.px(8)
        Txt {
            Layout.fillWidth: true
            text: "New Jira ticket" + (Jira.project ? " in " + Jira.project : "")
            font.pixelSize: Theme.fontSm
            color: Theme.subtext
        }
        Toggle { id: newTicket; onToggled: v => checked = v }
    }
    RowLayout {
        Layout.fillWidth: true
        visible: root.earlier
        spacing: Theme.px(8)
        Txt { text: "From"; font.pixelSize: Theme.fontSm; color: Theme.subtext }
        Input { id: from; Layout.preferredWidth: Theme.px(84); font.family: Theme.mono; horizontalAlignment: Text.AlignHCenter }
        Txt { text: "to"; font.pixelSize: Theme.fontSm; color: Theme.subtext }
        Input { id: to; Layout.preferredWidth: Theme.px(84); font.family: Theme.mono; horizontalAlignment: Text.AlignHCenter }
    }
    Txt {
        Layout.fillWidth: true
        visible: text !== ""
        text: root.error || Niriban.trackError || Jira.error
        color: Theme.bad
        font.pixelSize: Theme.fontXs
        wrapMode: Text.Wrap
    }
    RowLayout {
        Layout.fillWidth: true
        spacing: Theme.px(6)
        IconButton {
            active: true
            icon: root.earlier ? "check" : "play"
            label: root.editing ? "Save" : root.earlier ? "Add" : "Start"
            onClicked: root.submit(false)
        }
        IconButton { visible: root.editing; icon: "trash"; label: "Don't count"; iconColor: Theme.bad; onClicked: root.submit(true) }
        Item { Layout.fillWidth: true }
        IconButton { icon: "x"; label: "Cancel"; onClicked: root.done() }
    }

    component Input: TextField {
        leftPadding: Theme.px(10)
        rightPadding: Theme.px(10)
        color: Theme.text
        placeholderTextColor: Theme.muted
        font.family: Theme.font
        font.pixelSize: Theme.fontSm
        background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: parent.activeFocus ? Theme.accent : Theme.line }
        Keys.onReturnPressed: root.submit(false)
        Keys.onEscapePressed: root.done()
    }
}
