import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/format.mjs" as F

// Today at a glance: a ring toward the daily goal, key numbers, and the day as a coloured strip.
Card {
    id: root
    title: "Today"
    readonly property var today: Niriban.today
    readonly property real goal: Settings.s.dailyGoalHours * 3600

    RowLayout {
        Layout.fillWidth: true
        spacing: Theme.px(18)
        Item {
            implicitWidth: Theme.px(128)
            implicitHeight: Theme.px(128)
            Ring {
                anchors.fill: parent
                value: Niriban.trackedSec / Math.max(1, root.goal)
                thickness: Theme.px(10)
                from: Niriban.trackedSec >= root.goal ? Theme.good : Theme.accent
            }
            Column {
                anchors.centerIn: parent
                Txt {
                    anchors.horizontalCenter: parent.horizontalCenter
                    text: F.dur(Niriban.trackedSec)
                    font.pixelSize: Theme.fontXl
                    font.weight: Font.Bold
                }
                Txt {
                    anchors.horizontalCenter: parent.horizontalCenter
                    text: "of " + Settings.s.dailyGoalHours + "h goal"
                    color: Theme.muted
                    font.pixelSize: Theme.fontXs
                }
            }
        }
        GridLayout {
            Layout.fillWidth: true
            columns: 2
            rowSpacing: Theme.px(10)
            columnSpacing: Theme.px(10)
            Stat { label: "Meetings"; value: F.dur(root.today.meeting_sec); tone: Theme.bad }
            Stat { label: "Focus"; value: F.dur(Math.max(0, Niriban.trackedSec - root.today.meeting_sec)); tone: Theme.good }
            Stat { label: "Tasks"; value: root.today.tasks.filter(t => t.name !== "Unassigned").length; tone: Theme.accent2 }
            Stat { label: "Unassigned"; value: F.dur((root.today.tasks.find(t => t.name === "Unassigned") ?? { sec: 0 }).sec); tone: Theme.muted }
        }
    }

    DayStrip { Layout.fillWidth: true; Layout.topMargin: Theme.px(6) }

    component Stat: ColumnLayout {
        property string label
        property var value
        property color tone
        spacing: 0
        Layout.fillWidth: true
        RowLayout {
            spacing: Theme.px(6)
            Rectangle { implicitWidth: Theme.px(6); implicitHeight: Theme.px(6); radius: 3; color: parent.parent.tone }
            Txt { text: label; color: Theme.muted; font.pixelSize: Theme.fontXs }
        }
        Txt { text: value; font.pixelSize: Theme.fontLg; font.weight: Font.DemiBold }
    }
}
