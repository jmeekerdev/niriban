import Quickshell
import Quickshell.Wayland
import QtQuick
import qs.services

// Full-screen modal on the focused monitor: blurred-looking scrim, centred content, Esc or outside click closes.
PanelWindow {
    id: root
    required property var modelData
    property bool open: false
    property real dim: 0.55
    default property alias content: holder.data
    signal dismissed()

    screen: modelData
    readonly property bool shown: open && Ui.isFocused(modelData)
    visible: shown || fade.running
    anchors { top: true; bottom: true; left: true; right: true }
    exclusionMode: ExclusionMode.Ignore
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: shown ? WlrKeyboardFocus.Exclusive : WlrKeyboardFocus.None
    color: "transparent"

    Rectangle {
        anchors.fill: parent
        color: Theme.alpha(Theme.dark ? "#000000" : Theme.bg, root.dim)
        opacity: root.shown ? 1 : 0
        Behavior on opacity { NumberAnimation { id: fade; duration: Theme.normal } }
        MouseArea { anchors.fill: parent; onClicked: root.dismissed() }
    }

    Item {
        id: holder
        anchors.fill: parent
        opacity: root.shown ? 1 : 0
        scale: root.shown ? 1 : 0.97
        Behavior on opacity { NumberAnimation { duration: Theme.normal } }
        Behavior on scale { NumberAnimation { duration: Theme.normal; easing.type: Easing.OutCubic } }
        focus: root.shown
        Keys.onEscapePressed: root.dismissed()
    }
}
