import Quickshell
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/calendar.mjs" as Cal

// Date and time; the popup is a month calendar of your activity.
Rectangle {
    id: root
    property var screen
    readonly property string timeFmt: Cal.timeFormat(Settings.s)
    readonly property string dateFmt: Cal.dateFormat(Settings.s.dateFormat)
    implicitWidth: row.implicitWidth + Theme.px(20)
    implicitHeight: Theme.px(30)
    radius: height / 2
    color: pop.wanted ? Theme.alpha(Theme.accent, 0.18) : ma.containsMouse ? Theme.hover : "transparent"

    SystemClock {
        id: clock
        precision: root.timeFmt.includes("s") ? SystemClock.Seconds : SystemClock.Minutes
    }

    RowLayout {
        id: row
        anchors.centerIn: parent
        spacing: Theme.px(8)
        Txt {
            visible: root.dateFmt !== ""
            text: Qt.formatDate(clock.date, root.dateFmt)
            color: Theme.subtext
            font.pixelSize: Theme.fontSm
        }
        Txt {
            text: Qt.formatTime(clock.date, root.timeFmt)
            font.pixelSize: Theme.fontMd
            font.weight: Font.Bold
            font.features: { "tnum": 1 }
        }
    }
    MouseArea {
        id: ma
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: Ui.togglePopup("calendar", root.screen)
    }

    BarPopup {
        id: pop
        name: "calendar"
        barScreen: root.screen
        anchorItem: root
        contentWidth: Theme.px(320)
        Calendar { width: parent.width; today: clock.date; active: pop.wanted; onOpened: Ui.popup = "" }
    }
}
