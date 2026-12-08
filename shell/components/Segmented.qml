import QtQuick
import QtQuick.Layouts
import qs.services

// Segmented control with a sliding highlight.
Rectangle {
    id: root
    property var options: []     // [{key, label, icon}]
    property string current
    signal picked(string key)
    implicitHeight: Theme.px(36)
    radius: height / 2
    color: Theme.alpha(Theme.muted, 0.14)
    readonly property int idx: Math.max(0, options.findIndex(o => o.key === current))

    Rectangle {
        y: Theme.px(3)
        height: parent.height - Theme.px(6)
        width: (parent.width - Theme.px(6)) / Math.max(1, root.options.length)
        x: Theme.px(3) + width * root.idx
        radius: height / 2
        gradient: Gradient {
            orientation: Gradient.Horizontal
            GradientStop { position: 0; color: Theme.accent }
            GradientStop { position: 1; color: Theme.mix(Theme.accent, Theme.grad, 0.7) }
        }
        Behavior on x { NumberAnimation { duration: Theme.normal; easing.type: Easing.OutCubic } }
    }
    RowLayout {
        anchors.fill: parent
        anchors.margins: Theme.px(3)
        spacing: 0
        Repeater {
            model: root.options
            Item {
                required property var modelData
                required property int index
                Layout.fillWidth: true
                Layout.fillHeight: true
                Row {
                    anchors.centerIn: parent
                    spacing: Theme.px(6)
                    Icon { name: modelData.icon ?? "info"; visible: !!modelData.icon; size: Theme.px(15); color: index === root.idx ? Theme.onAccent : Theme.subtext; anchors.verticalCenter: parent.verticalCenter }
                    Txt { text: modelData.label; color: index === root.idx ? Theme.onAccent : Theme.subtext; font.weight: Font.DemiBold; font.pixelSize: Theme.fontSm; anchors.verticalCenter: parent.verticalCenter }
                }
                MouseArea { anchors.fill: parent; cursorShape: Qt.PointingHandCursor; onClicked: root.picked(modelData.key) }
            }
        }
    }
}
