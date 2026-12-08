import QtQuick
import QtQuick.Layouts
import qs.services

// Big toggle tile: icon, title and state line; filled with the accent when on.
Rectangle {
    id: root
    property string icon
    property string title
    property string subtitle: ""
    property bool on: false
    signal clicked()
    signal rightClicked()

    Layout.fillWidth: true
    implicitHeight: Theme.px(58)
    radius: Theme.radius
    color: on ? Theme.alpha(Theme.accent, 0.9) : ma.containsMouse ? Theme.hover : Theme.card
    border.color: on ? "transparent" : Theme.line
    Behavior on color { ColorAnimation { duration: Theme.fast } }
    scale: ma.pressed ? 0.97 : 1
    Behavior on scale { NumberAnimation { duration: Theme.fast } }

    RowLayout {
        anchors.fill: parent
        anchors.leftMargin: Theme.px(14)
        anchors.rightMargin: Theme.px(12)
        spacing: Theme.px(10)
        Rectangle {
            implicitWidth: Theme.px(32)
            implicitHeight: Theme.px(32)
            radius: width / 2
            color: root.on ? Theme.alpha(Theme.onAccent, 0.15) : Theme.alpha(Theme.accent, 0.14)
            Icon { anchors.centerIn: parent; name: root.icon; size: Theme.px(17); color: root.on ? Theme.onAccent : Theme.accent }
        }
        ColumnLayout {
            Layout.fillWidth: true
            spacing: 0
            Txt { Layout.fillWidth: true; text: root.title; font.weight: Font.DemiBold; font.pixelSize: Theme.fontSm; color: root.on ? Theme.onAccent : Theme.text }
            Txt { Layout.fillWidth: true; visible: text !== ""; text: root.subtitle; font.pixelSize: Theme.fontXs; color: root.on ? Theme.alpha(Theme.onAccent, 0.75) : Theme.muted }
        }
    }
    MouseArea {
        id: ma
        anchors.fill: parent
        hoverEnabled: true
        acceptedButtons: Qt.LeftButton | Qt.RightButton
        cursorShape: Qt.PointingHandCursor
        onClicked: m => m.button === Qt.RightButton ? root.rightClicked() : root.clicked()
    }
}
