import QtQuick
import QtQuick.Effects
import qs.services

// Translucent rounded surface with a hairline border, soft shadow and a faint top sheen.
Item {
    id: root
    property color color: Theme.panel
    property real radius: Theme.radius
    property bool shadow: true
    property bool sheen: true
    property color borderColor: Theme.line
    default property alias content: inner.data

    Rectangle {
        id: bgRect
        anchors.fill: parent
        radius: root.radius
        color: root.color
        border.color: root.borderColor
        border.width: 1
        visible: !root.shadow
    }

    MultiEffect {
        anchors.fill: bgRect
        source: bgRect
        visible: root.shadow
        shadowEnabled: true
        shadowColor: Theme.shadow
        shadowBlur: 0.9
        shadowVerticalOffset: Theme.px(3)
        autoPaddingEnabled: true
    }

    Rectangle {
        anchors.fill: parent
        anchors.margins: 1
        radius: root.radius - 1
        visible: root.sheen
        gradient: Gradient {
            GradientStop { position: 0; color: Theme.alpha("#ffffff", Theme.dark ? 0.05 : 0.35) }
            GradientStop { position: 0.45; color: Theme.alpha("#ffffff", 0) }
        }
    }

    Item {
        id: inner
        anchors.fill: parent
    }
}
