import QtQuick
import QtQuick.Layouts
import Quickshell.Services.UPower
import qs.services
import qs.components

// Battery gauge drawn in QML, with charge level colour and a bolt while charging; opens the System tab.
Item {
    id: root
    readonly property var dev: UPower.displayDevice
    readonly property bool present: dev && dev.isLaptopBattery && dev.isPresent
    readonly property real pct: present ? (dev.percentage > 1 ? dev.percentage / 100 : dev.percentage) : 0
    readonly property bool charging: present && (dev.state === UPowerDeviceState.Charging || dev.state === UPowerDeviceState.FullyCharged || dev.state === UPowerDeviceState.PendingCharge)
    readonly property color tone: charging ? Theme.good : pct < 0.1 ? Theme.bad : pct < 0.2 ? Theme.warn : Theme.text

    visible: present
    implicitWidth: row.implicitWidth + Theme.px(14)
    implicitHeight: Theme.px(30)

    Rectangle {
        anchors.fill: parent
        radius: height / 2
        color: ma.containsMouse ? Theme.hover : "transparent"
    }
    RowLayout {
        id: row
        anchors.centerIn: parent
        spacing: Theme.px(6)
        Item {
            implicitWidth: Theme.px(24)
            implicitHeight: Theme.px(13)
            Rectangle {
                id: shell
                width: parent.width - Theme.px(3)
                height: parent.height
                radius: Theme.px(3.5)
                color: "transparent"
                border.color: Theme.alpha(root.tone, 0.8)
                border.width: 1.5
                Rectangle {
                    x: Theme.px(2.5)
                    y: Theme.px(2.5)
                    height: parent.height - Theme.px(5)
                    width: Math.max(Theme.px(2), (parent.width - Theme.px(5)) * root.pct)
                    radius: Theme.px(1.5)
                    color: root.tone
                    Behavior on width { NumberAnimation { duration: Theme.slow } }
                }
            }
            Rectangle {
                anchors.left: shell.right
                anchors.leftMargin: 1
                anchors.verticalCenter: shell.verticalCenter
                width: Theme.px(2)
                height: Theme.px(5)
                radius: 1
                color: Theme.alpha(root.tone, 0.8)
            }
            Icon {
                anchors.centerIn: shell
                visible: root.charging
                name: "bolt"
                size: Theme.px(11)
                stroke: 2.4
                color: Theme.base
            }
        }
        Txt {
            text: Math.round(root.pct * 100) + "%"
            font.pixelSize: Theme.fontSm
            color: root.tone
        }
    }
    MouseArea {
        id: ma
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: Ui.toggleDrawer("system")
    }
}
