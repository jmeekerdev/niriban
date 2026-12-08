import QtQuick
import qs.services

// Thick rounded slider with an icon inside the track; value is 0–1.
Item {
    id: root
    property real value: 0
    property string icon: ""
    property color fill: Theme.accent
    signal moved(real value)
    signal iconClicked()

    implicitHeight: Theme.px(30)
    implicitWidth: Theme.px(200)

    Rectangle {
        id: track
        anchors.fill: parent
        radius: height / 2
        color: Theme.alpha(Theme.muted, 0.22)

        Rectangle {
            height: parent.height
            width: Math.max(height, parent.width * Math.max(0, Math.min(1, root.value)))
            radius: height / 2
            gradient: Gradient {
                orientation: Gradient.Horizontal
                GradientStop { position: 0; color: root.fill }
                GradientStop { position: 1; color: Qt.lighter(root.fill, 1.3) }
            }
            Behavior on width { NumberAnimation { duration: drag.pressed ? 0 : Theme.fast } }
        }
    }

    Icon {
        visible: root.icon !== ""
        name: root.icon
        size: Theme.px(16)
        color: root.value > 0.08 ? Theme.onAccent : Theme.text
        anchors.verticalCenter: parent.verticalCenter
        x: Theme.px(8)
        z: 2
        MouseArea {
            anchors.fill: parent
            anchors.margins: -4
            cursorShape: Qt.PointingHandCursor
            onClicked: root.iconClicked()
        }
    }

    MouseArea {
        id: drag
        anchors.fill: parent
        anchors.leftMargin: root.icon ? Theme.px(30) : 0
        cursorShape: Qt.PointingHandCursor
        function set(m) { root.moved(Math.max(0, Math.min(1, (m.x + anchors.leftMargin) / root.width))); }
        onPressed: m => set(m)
        onPositionChanged: m => { if (pressed) set(m); }
        onWheel: w => root.moved(Math.max(0, Math.min(1, root.value + (w.angleDelta.y > 0 ? 0.05 : -0.05))))
    }
}
