import QtQuick
import qs.services
import qs.components

// Bell with an unread badge; crossed out in do-not-disturb. Opens the System tab.
IconButton {
    icon: Settings.s.dnd ? "bell-off" : "bell"
    iconColor: Settings.s.dnd ? Theme.muted : Theme.text
    onClicked: { Notifs.markRead(); Ui.toggleDrawer("system"); }
    onRightClicked: Settings.s.dnd = !Settings.s.dnd

    Rectangle {
        visible: Notifs.unread > 0
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.margins: Theme.px(2)
        width: Math.max(height, count.implicitWidth + Theme.px(6))
        height: Theme.px(15)
        radius: height / 2
        color: Theme.bad
        Txt {
            id: count
            anchors.centerIn: parent
            text: Notifs.unread > 9 ? "9+" : Notifs.unread
            font.pixelSize: Theme.px(9.5)
            font.weight: Font.Bold
            color: "#ffffff"
        }
    }
}
