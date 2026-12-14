import QtQuick
import QtQuick.Layouts
import qs.services
import "../lib/calendar.mjs" as Cal
import "../lib/activity.mjs" as A
import "../lib/format.mjs" as F

// Month grid shaded by each day's tracked time against the goal, with a dot for meetings; click a day for its summary.
ColumnLayout {
    id: root
    property date today: new Date()
    property bool active: true   // on screen: months load only then
    property int offset: 0
    readonly property date month: new Date(today.getFullYear(), today.getMonth() + offset, 1)
    readonly property int lead: Cal.lead(month, Settings.s.weekStart)
    readonly property string monthKey: A.monthKey(month)
    readonly property string todayKey: A.dayKey(today)
    property string picked: ""    // the day whose summary is open
    property string hovered: ""
    spacing: Theme.px(8)

    signal opened()               // a day was opened in the web UI

    function refresh() { if (active) Activity.load(monthKey); }
    onActiveChanged: refresh()
    onMonthKeyChanged: { picked = ""; refresh(); }
    Component.onCompleted: refresh()

    function shade(level) { return level === 4 ? Theme.accent : Theme.alpha(Theme.accent, [0, 0.14, 0.27, 0.42][level]); }
    function title(key) { return Qt.formatDate(new Date(key + "T12:00"), "ddd d MMM"); }

    RowLayout {
        Layout.fillWidth: true
        Txt {
            Layout.fillWidth: true
            text: Qt.formatDate(root.month, "MMMM yyyy")
            font.pixelSize: Theme.fontLg
            font.weight: Font.Bold
        }
        IconButton { icon: "chev-l"; onClicked: root.offset-- }
        IconButton { icon: "calendar"; visible: root.offset !== 0; onClicked: root.offset = 0 }
        IconButton { icon: "chev-r"; onClicked: root.offset++ }
    }

    GridLayout {
        Layout.fillWidth: true
        columns: 7
        rowSpacing: Theme.px(2)
        columnSpacing: Theme.px(2)
        Repeater {
            model: Cal.weekdays(Settings.s.weekStart)
            Txt {
                required property string modelData
                Layout.fillWidth: true
                Layout.preferredWidth: 1   // equal columns regardless of text width
                horizontalAlignment: Text.AlignHCenter
                text: modelData
                color: Theme.muted
                font.pixelSize: Theme.fontXs
                font.weight: Font.Bold
            }
        }
        Repeater {
            model: 42
            Rectangle {
                id: cell
                required property int index
                readonly property date day: new Date(root.month.getFullYear(), root.month.getMonth(), index - root.lead + 1)
                readonly property string key: A.dayKey(day)
                readonly property bool inMonth: day.getMonth() === root.month.getMonth()
                readonly property bool isToday: key === root.todayKey
                readonly property bool past: inMonth && key <= root.todayKey
                readonly property var totals: past ? Activity.days[key] ?? null : null
                readonly property int level: A.level(totals?.tracked_sec, Reminders.goalHours)
                readonly property color ink: level === 4 ? Theme.onAccent : inMonth ? Theme.text : Theme.alpha(Theme.muted, 0.6)
                Layout.fillWidth: true
                Layout.preferredWidth: 1
                implicitHeight: Theme.px(34)
                radius: Theme.radiusSm
                color: root.shade(level)
                border.width: isToday ? 2 : root.picked === key || ma.containsMouse ? 1 : 0
                border.color: isToday ? Theme.text : Theme.subtext
                Txt {
                    anchors.centerIn: parent
                    text: cell.day.getDate()
                    color: cell.ink
                    font.weight: cell.isToday ? Font.Bold : Font.Normal
                    font.pixelSize: Theme.fontSm
                }
                Rectangle {
                    visible: (cell.totals?.meeting_sec ?? 0) >= 60
                    anchors { horizontalCenter: parent.horizontalCenter; bottom: parent.bottom; bottomMargin: Theme.px(4) }
                    width: Theme.px(4)
                    height: width
                    radius: width / 2
                    color: cell.level === 4 ? Theme.onAccent : Theme.bad
                }
                MouseArea {
                    id: ma
                    anchors.fill: parent
                    enabled: cell.past
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onContainsMouseChanged: if (containsMouse) root.hovered = cell.key; else if (root.hovered === cell.key) root.hovered = ""
                    onClicked: root.picked = root.picked === cell.key ? "" : cell.key
                }
            }
        }
    }

    // One line for the day under the pointer, else the month; the swatches explain the shading.
    RowLayout {
        Layout.fillWidth: true
        spacing: Theme.px(3)
        Txt {
            Layout.fillWidth: true
            readonly property var sum: A.total(Activity.days, root.monthKey)
            readonly property var day: Activity.days[root.hovered] ?? null
            text: root.hovered ? root.title(root.hovered) + "  ·  " + (day?.tracked_sec ? F.dur(day.tracked_sec) : "nothing tracked")
                    + (day?.meeting_sec >= 60 ? "  ·  " + F.dur(day.meeting_sec) + " meetings" : "")
                : sum.days ? `${F.dur(sum.sec)} over ${sum.days} ${sum.days === 1 ? "day" : "days"}` : "Nothing tracked"
            color: Theme.muted
            font.pixelSize: Theme.fontXs
        }
        Repeater {
            model: 4
            Rectangle {
                required property int index
                visible: root.hovered === ""
                implicitWidth: Theme.px(9)
                implicitHeight: implicitWidth
                radius: Theme.px(2)
                color: root.shade(index + 1)
            }
        }
        Txt { visible: root.hovered === "" && Reminders.goalHours > 0; text: " goal"; color: Theme.muted; font.pixelSize: Theme.fontXs }
    }

    // The picked day: its longest contexts and tasks, and the way to its full timeline.
    ColumnLayout {
        id: detail
        visible: root.picked !== ""
        readonly property var totals: Activity.days[root.picked] ?? null
        Layout.fillWidth: true
        spacing: Theme.px(4)
        Rectangle { Layout.fillWidth: true; implicitHeight: 1; color: Theme.line }
        RowLayout {
            Layout.fillWidth: true
            Txt {
                Layout.fillWidth: true
                text: root.picked ? root.title(root.picked) + (detail.totals?.tracked_sec ? "  ·  " + F.dur(detail.totals.tracked_sec) : "") : ""
                font.pixelSize: Theme.fontSm
                font.weight: Font.Bold
            }
            IconButton {
                icon: "clock"
                iconSize: Theme.px(13)
                label: "Open day"
                implicitHeight: Theme.px(26)
                onClicked: {
                    Niriban.run(["web", "-open", "-view", "day/" + root.picked]);
                    root.opened();
                }
            }
        }
        Repeater {
            model: detail.totals?.contexts ?? []
            RowLayout {
                required property var modelData
                Layout.fillWidth: true
                Txt { Layout.fillWidth: true; text: modelData.name; font.pixelSize: Theme.fontSm; color: Theme.subtext }
                Txt { text: F.dur(modelData.sec); font.pixelSize: Theme.fontSm; color: Theme.muted; font.features: { "tnum": 1 } }
            }
        }
        Txt {
            Layout.fillWidth: true
            visible: text !== ""
            text: (detail.totals?.tasks ?? []).map(t => `${t.name} ${F.dur(t.sec)}`).join("  ·  ")
            color: Theme.muted
            font.family: Theme.mono
            font.pixelSize: Theme.fontXs
        }
        Txt { visible: !detail.totals?.tracked_sec; text: "Nothing tracked"; color: Theme.muted; font.pixelSize: Theme.fontSm }
    }
}
