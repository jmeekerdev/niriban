import Quickshell
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/format.mjs" as F
import "../../lib/lock.mjs" as L

// Lock screen niriban widgets: the item the lock paused (or a running timer), then the next reminder and waiting check-ins.
ColumnLayout {
    id: root
    property var paused: null
    // A timer you started keeps crediting through the lock, so it shows live instead of paused.
    readonly property var timer: Niriban.current?.manual ? Niriban.current : null
    readonly property var item: timer ?? paused
    readonly property color tone: timer ? Theme.good : Theme.warn
    readonly property var next: Reminders.upcoming.length ? Reminders.upcoming[0] : null
    readonly property int waiting: Niriban.prompts.length
    spacing: Theme.px(10)

    Glass {
        id: card
        visible: Settings.s.lockShowPaused && !!root.item
        Layout.fillWidth: true
        implicitHeight: body.implicitHeight + Theme.px(28)
        radius: Theme.radius
        RowLayout {
            id: body
            x: Theme.px(16)
            width: parent.width - Theme.px(32)
            anchors.verticalCenter: parent.verticalCenter
            spacing: Theme.px(14)
            Rectangle {
                implicitWidth: Theme.px(40)
                implicitHeight: implicitWidth
                radius: width / 2
                color: Theme.alpha(root.tone, 0.18)
                Icon { anchors.centerIn: parent; name: root.timer ? "play" : "pause"; color: root.tone; size: Theme.px(18) }
            }
            ColumnLayout {
                Layout.fillWidth: true
                spacing: Theme.px(4)
                SectionLabel {
                    text: root.timer ? "Timer running" : root.paused ? "Paused at " + Qt.formatTime(new Date(root.paused.at), Settings.s.clock24 ? "HH:mm" : "h:mm AP") : ""
                    color: root.tone
                }
                Txt {
                    Layout.fillWidth: true
                    text: root.item?.label ?? ""
                    font.pixelSize: Theme.fontLg
                    font.weight: Font.DemiBold
                    elide: Text.ElideRight
                }
                Row {
                    spacing: Theme.px(6)
                    visible: !!root.item?.task || !!root.item?.meeting
                    Chip { visible: !!root.item?.task; icon: "target"; text: root.item?.task ?? ""; tone: Theme.accent2; mono: true }
                    Chip { visible: !!root.item?.meeting; icon: "video"; text: "Meeting"; tone: Theme.bad }
                }
            }
            Txt {
                text: root.timer ? F.clock(Niriban.currentSec) : root.paused ? F.clock(root.paused.sec) : ""
                font.family: Theme.mono
                font.pixelSize: Theme.fontXl
                color: root.timer ? Theme.good : Theme.subtext
            }
        }
    }

    Flow {
        Layout.fillWidth: true
        spacing: Theme.px(10)
        visible: Settings.s.lockShowUpcoming && (!!root.next || root.waiting > 0)
        Pill {
            visible: !!root.next
            icon: "clock"
            text: root.next ? L.hhmm(root.next.at, Settings.s.clock24) + "  " + root.next.text : ""
        }
        Pill {
            visible: root.waiting > 0
            icon: "bell"
            text: root.waiting === 1 ? "1 check-in waiting" : root.waiting + " check-ins waiting"
        }
    }

    component Pill: Glass {
        id: pill
        property string icon
        property string text
        implicitWidth: Math.min(row.implicitWidth + Theme.px(28), root.width)
        implicitHeight: Theme.px(36)
        radius: height / 2
        RowLayout {
            id: row
            anchors.centerIn: parent
            width: Math.min(implicitWidth, parent.width - Theme.px(28))
            spacing: Theme.px(8)
            Icon { name: pill.icon; color: Theme.accent; size: Theme.px(14) }
            Txt { Layout.fillWidth: true; text: pill.text; font.pixelSize: Theme.fontSm; elide: Text.ElideRight }
        }
    }
}
