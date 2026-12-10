import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.services
import qs.components
import "../../lib/jira.mjs" as J
import "../../lib/track.mjs" as T

// Your Jira tickets, or a search; each opens a workspace of its own or starts a timer, and new ones can be filed here.
Card {
    id: root
    title: "Jira"
    visible: Jira.enabled
    property bool creating: false
    property bool showAll: false
    collapsed: Settings.s.jiraCollapsed

    headerExtra: [
        IconButton { icon: "plus"; tip: "New ticket"; onClicked: { root.creating = !root.creating; if (root.creating) summary.forceActiveFocus(); } },
        IconButton { icon: "refresh"; tip: "Refresh"; onClicked: Jira.refresh() },
        IconButton {
            icon: Settings.s.jiraCollapsed ? "chev-d" : "chev-u"
            tip: Settings.s.jiraCollapsed ? "Show tickets" : "Hide tickets"
            onClicked: Settings.s.jiraCollapsed = !Settings.s.jiraCollapsed
        }
    ]

    ColumnLayout {
        Layout.fillWidth: true
        visible: root.creating
        spacing: Theme.px(8)
        Input {
            id: summary
            Layout.fillWidth: true
            placeholderText: "New ticket summary" + (Jira.project ? " (" + Jira.project + ")" : "")
            Keys.onReturnPressed: root.create({ open: true })
            Keys.onEscapePressed: root.creating = false
        }
        RowLayout {
            Layout.fillWidth: true
            spacing: Theme.px(6)
            IconButton { active: true; icon: "layers"; label: "Workspace"; tip: "Create it and open its workspace"; onClicked: root.create({ open: true }) }
            IconButton { icon: "play"; label: "Track"; tip: "Create it and start a timer on it"; onClicked: root.create({ track: { label: summary.text.trim() } }) }
            IconButton { icon: "check"; label: "Create"; tip: "Just create it"; onClicked: root.create(null) }
            Item { Layout.fillWidth: true }
            IconButton { icon: "x"; onClicked: root.creating = false }
        }
    }

    Input {
        id: search
        Layout.fillWidth: true
        placeholderText: "Search tickets, or a key like OPS-12"
        onTextChanged: debounce.restart()
        Keys.onEscapePressed: text = ""
        Timer { id: debounce; interval: 400; onTriggered: Jira.search(search.text) }
    }
    Txt {
        Layout.fillWidth: true
        visible: text !== ""
        text: Jira.error
        color: Theme.bad
        font.pixelSize: Theme.fontXs
        wrapMode: Text.Wrap
    }
    Txt {
        text: Jira.loading ? "Loading…" : Jira.issues.length === 0 ? "No open tickets" : Jira.query.trim() ? "Not assigned to you" : "Assigned to you"
        color: Theme.muted
        font.pixelSize: Theme.fontXs
    }

    Repeater {
        model: Jira.issues.slice(0, root.showAll ? 10 : Settings.s.jiraRows)
        Rectangle {
            id: issue
            required property var modelData
            Layout.fillWidth: true
            implicitHeight: row.implicitHeight + Theme.px(6)
            radius: Theme.radiusSm
            color: hover.hovered ? Theme.hover : "transparent"
            HoverHandler { id: hover }
            RowLayout {
                id: row
                anchors.fill: parent
                anchors.leftMargin: Theme.px(4)
                spacing: Theme.px(8)
                Chip { text: issue.modelData.key; tone: Theme.accent2; mono: true; implicitHeight: Theme.px(20) }
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 0
                    Txt { Layout.fillWidth: true; text: issue.modelData.summary; font.pixelSize: Theme.fontSm; elide: Text.ElideRight }
                    Txt {
                        Layout.fillWidth: true
                        text: issue.modelData.status + (issue.modelData.assignee && Jira.query.trim() ? " · " + issue.modelData.assignee : "")
                        color: Theme.muted
                        font.pixelSize: Theme.fontXs
                        elide: Text.ElideRight
                    }
                }
                IconButton { icon: "layers"; tip: "Open a workspace for it"; onClicked: Jira.open(issue.modelData.key) }
                IconButton { icon: "play"; tip: "Start a timer on it"; onClicked: Niriban.track(T.startArgs({ label: J.issueLabel(issue.modelData), task: issue.modelData.key })) }
            }
        }
    }

    IconButton {
        readonly property int hidden: Math.min(10, Jira.issues.length) - Settings.s.jiraRows
        visible: hidden > 0
        icon: root.showAll ? "chev-u" : "chev-d"
        label: root.showAll ? "Fewer" : hidden + " more"
        onClicked: root.showAll = !root.showAll
    }

    function create(next) {
        const text = summary.text.trim();
        if (!text) return summary.forceActiveFocus();
        Jira.create(text, next);
        summary.text = "";
        creating = false;
    }

    component Input: TextField {
        leftPadding: Theme.px(10)
        rightPadding: Theme.px(10)
        color: Theme.text
        placeholderTextColor: Theme.muted
        font.family: Theme.font
        font.pixelSize: Theme.fontSm
        background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: parent.activeFocus ? Theme.accent : Theme.line }
    }
}
