import QtQuick
import qs.services

// Round hover-highlighted button with an icon and optional label.
Rectangle {
    id: root
    property string icon: "info"
    property string label: ""
    property color iconColor: active ? Theme.onAccent : Theme.text
    property bool active: false
    property real iconSize: Theme.px(18)
    property string tip: ""
    signal clicked(var mouse)
    signal rightClicked()
    signal wheel(var event)

    implicitHeight: Theme.px(30)
    implicitWidth: label ? row.implicitWidth + Theme.px(20) : implicitHeight
    radius: height / 2
    color: active ? Theme.accent : mouse.containsMouse ? Theme.hover : "transparent"
    Behavior on color { ColorAnimation { duration: Theme.fast } }

    Row {
        id: row
        anchors.centerIn: parent
        spacing: Theme.px(6)
        Icon {
            name: root.icon
            size: root.iconSize
            color: root.iconColor
            anchors.verticalCenter: parent.verticalCenter
        }
        Txt {
            visible: root.label !== ""
            text: root.label
            color: root.iconColor
            font.pixelSize: Theme.fontSm
            font.weight: Font.Medium
            anchors.verticalCenter: parent.verticalCenter
        }
    }

    MouseArea {
        id: mouse
        anchors.fill: parent
        hoverEnabled: true
        acceptedButtons: Qt.LeftButton | Qt.RightButton
        cursorShape: Qt.PointingHandCursor
        onClicked: m => m.button === Qt.RightButton ? root.rightClicked() : root.clicked(m)
        onWheel: w => root.wheel(w)
    }
    scale: mouse.pressed ? 0.94 : 1
    Behavior on scale { NumberAnimation { duration: Theme.fast; easing.type: Easing.OutCubic } }
}
