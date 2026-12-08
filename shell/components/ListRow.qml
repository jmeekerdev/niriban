import QtQuick
import QtQuick.Layouts
import qs.services

// Clickable row with an icon, title, subtitle and a trailing item slot.
Rectangle {
    id: root
    property string icon: ""
    property string title: ""
    property string subtitle: ""
    property bool selected: false
    property color iconColor: selected ? Theme.accent : Theme.subtext
    default property alias trailing: tail.data
    signal clicked()

    implicitHeight: Theme.px(subtitle ? 48 : 38)
    radius: Theme.radiusSm
    color: selected ? Theme.alpha(Theme.accent, 0.14) : ma.containsMouse ? Theme.hover : "transparent"
    Behavior on color { ColorAnimation { duration: Theme.fast } }

    RowLayout {
        anchors.fill: parent
        anchors.leftMargin: Theme.px(10)
        anchors.rightMargin: Theme.px(10)
        spacing: Theme.px(10)
        Icon {
            visible: root.icon !== ""
            name: root.icon
            color: root.iconColor
            size: Theme.px(18)
        }
        ColumnLayout {
            Layout.fillWidth: true
            spacing: 0
            Txt {
                Layout.fillWidth: true
                text: root.title
                font.pixelSize: Theme.fontMd
                font.weight: root.selected ? Font.DemiBold : Font.Normal
            }
            Txt {
                Layout.fillWidth: true
                visible: root.subtitle !== ""
                text: root.subtitle
                font.pixelSize: Theme.fontXs
                color: Theme.muted
            }
        }
        Row {
            id: tail
            spacing: Theme.px(6)
        }
    }
    MouseArea {
        id: ma
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.clicked()
        z: -1
    }
}
