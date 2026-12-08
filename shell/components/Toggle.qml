import QtQuick
import qs.services

// Pill switch.
Rectangle {
    id: root
    property bool checked: false
    signal toggled(bool value)

    implicitWidth: Theme.px(40)
    implicitHeight: Theme.px(22)
    radius: height / 2
    color: checked ? Theme.accent : Theme.alpha(Theme.muted, 0.35)
    Behavior on color { ColorAnimation { duration: Theme.fast } }

    Rectangle {
        width: parent.height - Theme.px(6)
        height: width
        radius: width / 2
        y: Theme.px(3)
        x: root.checked ? parent.width - width - Theme.px(3) : Theme.px(3)
        color: root.checked ? Theme.onAccent : Theme.text
        Behavior on x { NumberAnimation { duration: Theme.normal; easing.type: Easing.OutBack } }
    }
    MouseArea {
        anchors.fill: parent
        cursorShape: Qt.PointingHandCursor
        onClicked: root.toggled(!root.checked)
    }
}
