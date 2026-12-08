import Quickshell
import QtQuick
import qs.services

// A glass dropdown attached under (or above) a bar button; one is open at a time, per Ui.popup.
PopupWindow {
    id: root
    required property string name
    required property var screen
    required property var barWindow
    property Item anchorItem
    default property alias content: body.data
    property int contentWidth: Theme.px(340)

    readonly property bool wanted: Ui.popup === name && Ui.popupScreen === (screen?.name ?? "")
    readonly property bool top: Settings.s.barPosition !== "bottom"

    anchor.window: barWindow
    anchor.item: anchorItem
    anchor.edges: top ? Edges.Bottom : Edges.Top
    anchor.gravity: top ? Edges.Bottom : Edges.Top
    anchor.margins.top: top ? Theme.px(10) : 0
    anchor.margins.bottom: top ? 0 : Theme.px(10)
    grabFocus: Quickshell.env("NIRIBAN_SHELL_NOGRAB") !== "1" // headless tests have no pointer to grab with
    color: "transparent"
    implicitWidth: contentWidth + Theme.px(24)
    implicitHeight: body.childrenRect.height + Theme.pad * 2 + Theme.px(24)
    visible: wanted || fade.running

    onVisibleChanged: if (!visible && wanted) Ui.popup = ""

    Glass {
        id: glass
        anchors.fill: parent
        anchors.margins: Theme.px(12)
        color: Theme.panelStrong
        opacity: root.wanted ? 1 : 0
        scale: root.wanted ? 1 : 0.96
        transformOrigin: root.top ? Item.Top : Item.Bottom
        Behavior on opacity { NumberAnimation { id: fade; duration: Theme.fast } }
        Behavior on scale { NumberAnimation { duration: Theme.normal; easing.type: Easing.OutCubic } }

        Item {
            id: body
            x: Theme.pad
            y: Theme.pad
            width: root.contentWidth - Theme.pad * 2 + Theme.px(24) - Theme.px(24)
        }
    }
}
