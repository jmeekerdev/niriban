import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/format.mjs" as F

// The context niriban is crediting now, large, with task, user and meeting chips and a running timer.
Glass {
    id: root
    readonly property var cur: Niriban.current
    readonly property color tone: !Niriban.connected ? Theme.warn : !cur ? Theme.muted : cur.meeting ? Theme.bad : cur.confidence === "low" ? Theme.info : Theme.good
    Layout.fillWidth: true
    implicitHeight: col.implicitHeight + Theme.pad * 2
    color: Theme.card
    shadow: false
    borderColor: Theme.alpha(tone, 0.45)

    // Soft wash of the status colour behind the content.
    Rectangle {
        anchors.fill: parent
        anchors.margins: 1
        radius: Theme.radius - 1
        gradient: Gradient {
            orientation: Gradient.Horizontal
            GradientStop { position: 0; color: Theme.alpha(root.tone, 0.16) }
            GradientStop { position: 1; color: Theme.alpha(root.tone, 0) }
        }
    }

    ColumnLayout {
        id: col
        x: Theme.pad
        y: Theme.pad
        width: parent.width - Theme.pad * 2
        spacing: Theme.px(6)

        RowLayout {
            Layout.fillWidth: true
            SectionLabel { text: !Niriban.connected ? "Offline" : root.cur ? "Now" : "Away"; color: root.tone; Layout.fillWidth: true }
            Txt {
                visible: !!root.cur
                text: root.cur ? "since " + Qt.formatTime(new Date(Date.now() - Niriban.currentSec * 1000), Settings.s.clock24 ? "HH:mm" : "h:mm AP") : ""
                color: Theme.muted
                font.pixelSize: Theme.fontXs
            }
        }
        RowLayout {
            Layout.fillWidth: true
            spacing: Theme.px(12)
            Txt {
                Layout.fillWidth: true
                text: !Niriban.connected ? "The niriban daemon isn't running" : root.cur ? root.cur.label : "Nothing is being credited"
                font.pixelSize: Theme.fontLg
                font.weight: Font.Bold
                wrapMode: Text.Wrap
                maximumLineCount: 2
            }
            Txt {
                visible: !!root.cur
                text: F.clock(Niriban.currentSec)
                font.family: Theme.mono
                font.pixelSize: Theme.fontXl
                font.weight: Font.Medium
                color: root.tone
            }
        }
        Txt {
            visible: !Niriban.connected
            Layout.fillWidth: true
            text: "Start it with: systemctl --user start niriban"
            font.family: Theme.mono
            font.pixelSize: Theme.fontSm
            color: Theme.subtext
        }
        Flow {
            Layout.fillWidth: true
            spacing: Theme.px(6)
            visible: !!root.cur
            Chip { visible: !!root.cur?.task; icon: "target"; text: root.cur?.task ?? ""; tone: Theme.accent2; mono: true }
            Chip { visible: !!root.cur?.meeting; icon: "video"; text: "Meeting"; tone: Theme.bad }
            Chip { visible: !!root.cur?.user; icon: "bot"; text: root.cur?.user ?? ""; tone: Theme.info }
            Chip { visible: root.cur?.confidence === "low"; icon: "info"; text: "Low confidence"; tone: Theme.info }
            Chip { visible: !!root.cur && !root.cur.task && !root.cur.meeting; icon: "target"; text: "No task"; tone: Theme.muted }
            Chip { visible: !!root.cur?.manual; icon: "clock"; text: "Manual"; tone: Theme.accent }
        }
        RowLayout {
            Layout.fillWidth: true
            visible: Niriban.connected && !Niriban.trackOpen
            spacing: Theme.px(6)
            IconButton { visible: !!root.cur?.manual; active: true; icon: "stop"; label: "Stop timer"; onClicked: Niriban.track(["stop"]) }
            IconButton { icon: "plus"; label: "Track time"; onClicked: Niriban.trackOpen = true }
        }
        Loader {
            Layout.fillWidth: true
            Layout.topMargin: Theme.px(4)
            active: Niriban.trackOpen
            visible: active
            sourceComponent: TrackForm { onDone: Niriban.trackOpen = false }
        }
    }
}
