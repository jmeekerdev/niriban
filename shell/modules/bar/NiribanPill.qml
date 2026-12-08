import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/format.mjs" as F

// What niriban is crediting right now: status dot, context, task chip and a live timer over a goal progress line.
Item {
    id: root
    property var screen
    property var barWindow
    readonly property var cur: Niriban.current
    readonly property bool meeting: cur?.meeting ?? false
    readonly property bool low: cur?.confidence === "low"
    readonly property color tone: !Niriban.connected ? Theme.warn : !cur ? Theme.muted : meeting ? Theme.bad : low ? Theme.info : Theme.good
    readonly property real progress: Niriban.trackedSec / Math.max(1, Settings.s.dailyGoalHours * 3600)

    implicitWidth: row.implicitWidth + Theme.px(20)
    implicitHeight: parent ? parent.height : Theme.px(30)
    width: implicitWidth
    Behavior on implicitWidth { NumberAnimation { duration: Theme.normal; easing.type: Easing.OutCubic } }

    Rectangle {
        anchors.fill: parent
        radius: height / 2
        color: hover.containsMouse || Ui.drawerOpen ? Theme.hover : "transparent"
        Behavior on color { ColorAnimation { duration: Theme.fast } }
    }

    RowLayout {
        id: row
        anchors.centerIn: parent
        spacing: Theme.px(8)

        // Status dot with a soft halo; pulses during meetings.
        Item {
            implicitWidth: Theme.px(12)
            implicitHeight: Theme.px(12)
            Layout.alignment: Qt.AlignVCenter
            Rectangle {
                id: halo
                anchors.centerIn: parent
                width: parent.width * 2
                height: width
                radius: width / 2
                color: Theme.alpha(root.tone, 0.25)
                SequentialAnimation on scale {
                    running: (root.meeting || !!root.cur) && !Settings.s.reduceMotion
                    loops: Animation.Infinite
                    NumberAnimation { from: 0.5; to: 1.0; duration: root.meeting ? 700 : 1600; easing.type: Easing.OutQuad }
                    NumberAnimation { from: 1.0; to: 0.5; duration: root.meeting ? 700 : 1600; easing.type: Easing.InQuad }
                }
            }
            Rectangle {
                anchors.centerIn: parent
                width: Theme.px(8)
                height: width
                radius: width / 2
                color: root.tone
                Behavior on color { ColorAnimation { duration: Theme.normal } }
            }
        }

        Icon {
            visible: root.meeting || !!root.cur?.user || !Niriban.connected
            name: !Niriban.connected ? "warn" : root.meeting ? "video" : "bot"
            size: Theme.px(16)
            color: root.tone
            Layout.alignment: Qt.AlignVCenter
        }

        Txt {
            Layout.alignment: Qt.AlignVCenter
            Layout.maximumWidth: Theme.px(300)
            text: !Niriban.connected ? "niriban offline" : !root.cur ? "Away" : root.cur.label + (root.low ? " ?" : "")
            font.weight: Font.DemiBold
            font.italic: root.low
            font.pixelSize: Theme.fontSm
            color: root.cur ? Theme.text : Theme.subtext
        }

        // Task chip.
        Rectangle {
            visible: Niriban.connected && !!root.cur?.task
            Layout.alignment: Qt.AlignVCenter
            implicitHeight: Theme.px(20)
            implicitWidth: taskText.implicitWidth + Theme.px(14)
            radius: height / 2
            color: Theme.alpha(Theme.accent2, 0.18)
            border.color: Theme.alpha(Theme.accent2, 0.5)
            Txt {
                id: taskText
                anchors.centerIn: parent
                text: root.cur?.task ?? ""
                color: Theme.accent2
                font.family: Theme.mono
                font.pixelSize: Theme.fontXs
                font.weight: Font.Bold
            }
        }

        Txt {
            Layout.alignment: Qt.AlignVCenter
            visible: Niriban.connected
            text: root.cur ? F.clock(Niriban.currentSec) : F.dur(Niriban.trackedSec)
            font.family: Theme.mono
            font.pixelSize: Theme.fontSm
            color: Theme.subtext
        }
    }

    // Today's progress toward the daily goal, as a thin gradient line along the bottom.
    Rectangle {
        anchors.bottom: parent.bottom
        anchors.horizontalCenter: parent.horizontalCenter
        width: parent.width - Theme.px(24)
        height: Theme.px(2)
        radius: 1
        color: Theme.alpha(Theme.muted, 0.18)
        visible: Niriban.connected
        Rectangle {
            height: parent.height
            radius: 1
            width: parent.width * Math.min(1, root.progress)
            gradient: Gradient {
                orientation: Gradient.Horizontal
                GradientStop { position: 0; color: Theme.accent }
                GradientStop { position: 1; color: root.progress >= 1 ? Theme.good : Theme.grad }
            }
            Behavior on width { NumberAnimation { duration: Theme.slow; easing.type: Easing.OutCubic } }
        }
    }

    MouseArea {
        id: hover
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: Ui.toggleDrawer("today")
    }
}
