import QtQuick
import QtQuick.Layouts
import qs.services

// Small tinted label with an optional icon.
Rectangle {
    id: root
    property string text
    property string icon: ""
    property color tone: Theme.accent
    property bool mono: false
    implicitHeight: Theme.px(24)
    implicitWidth: row.implicitWidth + Theme.px(16)
    radius: height / 2
    color: Theme.alpha(tone, 0.15)
    border.color: Theme.alpha(tone, 0.4)
    Row {
        id: row
        anchors.centerIn: parent
        spacing: Theme.px(5)
        Icon { visible: root.icon !== ""; name: root.icon; size: Theme.px(13); color: root.tone; anchors.verticalCenter: parent.verticalCenter }
        Txt {
            text: root.text
            color: root.tone
            font.pixelSize: Theme.fontXs
            font.weight: Font.Bold
            font.family: root.mono ? Theme.mono : Theme.font
            anchors.verticalCenter: parent.verticalCenter
        }
    }
}
