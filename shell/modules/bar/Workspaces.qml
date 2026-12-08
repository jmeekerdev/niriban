import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// This monitor's workspaces: the active one is a glowing pill, others are dots (filled when they hold windows).
RowLayout {
    id: root
    property string output
    spacing: Theme.px(5)
    visible: Niri.available
    Layout.leftMargin: Theme.px(4)
    Layout.rightMargin: Theme.px(4)

    readonly property var list: Niri.workspacesOn(output).filter((w, i, all) => w.is_active || w.active_window_id !== null || Niri.windowsOn(w.id).length > 0 || i < all.length - 1)

    Repeater {
        model: root.list
        delegate: Rectangle {
            id: ws
            required property var modelData
            readonly property bool active: modelData.is_active
            readonly property int count: Niri.windowsOn(modelData.id).length
            readonly property bool focused: modelData.is_focused
            Layout.alignment: Qt.AlignVCenter
            implicitHeight: Theme.px(active ? 22 : 10)
            implicitWidth: active ? Math.max(Theme.px(34), label.implicitWidth + Theme.px(18)) : Theme.px(10)
            radius: height / 2
            color: modelData.is_urgent ? Theme.bad : count > 0 ? Theme.subtext : "transparent"
            border.width: active || count > 0 ? 0 : 1.5
            border.color: Theme.muted
            gradient: active ? activeGradient : null
            opacity: active && !focused ? 0.75 : 1

            Behavior on implicitWidth { NumberAnimation { duration: Theme.normal; easing.type: Easing.OutBack } }
            Behavior on implicitHeight { NumberAnimation { duration: Theme.normal; easing.type: Easing.OutCubic } }

            Gradient {
                id: activeGradient
                orientation: Gradient.Horizontal
                GradientStop { position: 0; color: Theme.accent }
                GradientStop { position: 1; color: Theme.grad }
            }

            Txt {
                id: label
                anchors.centerIn: parent
                visible: ws.active
                text: (ws.modelData.name ?? ws.modelData.idx) + (ws.count > 1 ? "  ·" + ws.count : "")
                color: Theme.onAccent
                font.pixelSize: Theme.fontSm
                font.weight: Font.Bold
            }
            MouseArea {
                anchors.fill: parent
                anchors.margins: -Theme.px(4)
                cursorShape: Qt.PointingHandCursor
                onClicked: Niri.focusWorkspace(ws.modelData.id)
            }
        }
    }

    WheelHandler {
        onWheel: e => Niri.action(e.angleDelta.y > 0 ? { FocusWorkspaceUp: {} } : { FocusWorkspaceDown: {} })
    }
}
