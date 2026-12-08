import Quickshell
import Quickshell.Wayland
import QtQuick
import QtQuick.Layouts
import qs.services

// Toasts in the corner of the focused monitor, under the bar; hover pauses the timeout.
PanelWindow {
    id: root
    required property var modelData
    screen: modelData
    visible: Ui.isFocused(modelData) && !Ui.drawerOpen && Notifs.popups.length > 0
    readonly property bool top: Settings.s.barPosition !== "bottom"

    anchors { top: root.top; bottom: !root.top; right: true }
    margins.top: top ? Theme.barHeight + Theme.barMargin + Theme.px(8) : 0
    margins.bottom: top ? 0 : Theme.barHeight + Theme.barMargin + Theme.px(8)
    margins.right: Theme.px(10)
    implicitWidth: Theme.px(400)
    implicitHeight: stack.implicitHeight + Theme.px(20)
    exclusionMode: ExclusionMode.Ignore
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "niriban-notifications"
    color: "transparent"

    ColumnLayout {
        id: stack
        width: parent.width - Theme.px(20)
        x: Theme.px(10)
        y: Theme.px(10)
        spacing: Theme.px(8)

        Repeater {
            model: ScriptModel { values: Notifs.popups; objectProp: "key" }
            NotificationCard {
                id: card
                required property var modelData
                entry: modelData
                Layout.fillWidth: true
                onClosed: Notifs.close(modelData)

                opacity: 0
                property real slide: Theme.px(40)
                transform: Translate { x: card.slide }
                Component.onCompleted: { opacity = 1; slide = 0; }
                Behavior on opacity { NumberAnimation { duration: Theme.normal } }
                Behavior on slide { NumberAnimation { duration: Theme.slow; easing.type: Easing.OutCubic } }

                HoverHandler { id: hover }
                Timer {
                    interval: card.modelData.timeout
                    running: card.modelData.timeout > 0 && !hover.hovered
                    onTriggered: Notifs.dismissPopup(card.modelData.key)
                }
            }
        }
    }
}
