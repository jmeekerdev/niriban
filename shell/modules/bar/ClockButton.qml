import Quickshell
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// Date and time; the popup is a month calendar.
Rectangle {
    id: root
    property var screen
    property var barWindow
    implicitWidth: row.implicitWidth + Theme.px(20)
    implicitHeight: Theme.px(30)
    radius: height / 2
    color: pop.wanted ? Theme.alpha(Theme.accent, 0.18) : ma.containsMouse ? Theme.hover : "transparent"

    SystemClock {
        id: clock
        precision: Settings.s.showSeconds ? SystemClock.Seconds : SystemClock.Minutes
    }

    RowLayout {
        id: row
        anchors.centerIn: parent
        spacing: Theme.px(8)
        Txt {
            text: Qt.formatDate(clock.date, "ddd d MMM")
            color: Theme.subtext
            font.pixelSize: Theme.fontSm
        }
        Txt {
            text: Qt.formatTime(clock.date, (Settings.s.clock24 ? "HH:mm" : "h:mm") + (Settings.s.showSeconds ? ":ss" : "") + (Settings.s.clock24 ? "" : " AP"))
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
        screen: root.screen
        barWindow: root.barWindow
        anchorItem: root
        contentWidth: Theme.px(320)
        Calendar { width: parent.width; today: clock.date }
    }
}
