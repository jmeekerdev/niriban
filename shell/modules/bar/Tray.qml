import Quickshell
import Quickshell.Widgets
import Quickshell.Services.SystemTray
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// Status notifier items: click activates, right-click opens the item's menu.
RowLayout {
    id: root
    property var barWindow
    spacing: Theme.px(2)
    visible: SystemTray.items.values.length > 0

    Repeater {
        model: SystemTray.items
        Rectangle {
            id: item
            required property var modelData
            implicitWidth: Theme.px(28)
            implicitHeight: Theme.px(28)
            radius: height / 2
            color: ma.containsMouse ? Theme.hover : "transparent"
            IconImage {
                anchors.centerIn: parent
                implicitSize: Theme.px(17)
                source: item.modelData.icon
            }
            Rectangle {
                visible: item.modelData.status === Status.NeedsAttention
                width: Theme.px(6); height: width; radius: width / 2
                color: Theme.bad
                anchors.right: parent.right; anchors.top: parent.top; anchors.margins: Theme.px(3)
            }
            QsMenuAnchor {
                id: menu
                menu: item.modelData.menu
                anchor.window: root.barWindow
                anchor.item: item
                anchor.edges: Settings.s.barPosition === "bottom" ? Edges.Top : Edges.Bottom
                anchor.gravity: Settings.s.barPosition === "bottom" ? Edges.Top : Edges.Bottom
            }
            MouseArea {
                id: ma
                anchors.fill: parent
                hoverEnabled: true
                acceptedButtons: Qt.LeftButton | Qt.RightButton | Qt.MiddleButton
                onClicked: m => {
                    if (m.button === Qt.RightButton || item.modelData.onlyMenu) {
                        if (item.modelData.hasMenu) menu.open();
                    } else if (m.button === Qt.MiddleButton) {
                        item.modelData.secondaryActivate();
                    } else {
                        item.modelData.activate();
                    }
                }
                onWheel: w => item.modelData.scroll(w.angleDelta.y, false)
            }
        }
    }
}
