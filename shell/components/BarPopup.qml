import Quickshell
import Quickshell.Wayland
import QtQuick
import qs.services

// A glass dropdown under (or above) a bar button; one is open at a time, per Ui.popup.
// It fills the screen beside the bar so a click anywhere outside the glass closes it.
PanelWindow {
    id: root
    required property string name
    required property var barScreen     // read instead of `screen`, which changes as the window maps
    property Item anchorItem
    default property alias content: body.data
    property int contentWidth: Theme.px(340)

    property string barName: ""         // read once, like the bar's output
    Component.onCompleted: barName = barScreen?.name ?? ""
    readonly property bool wanted: Ui.popup === name && barName !== "" && Ui.popupScreen === barName
    readonly property bool top: Settings.s.barPosition !== "bottom"
    property real anchorX: 0

    screen: barScreen
    anchors { top: true; bottom: true; left: true; right: true }
    exclusionMode: ExclusionMode.Normal
    exclusiveZone: 0
    WlrLayershell.layer: WlrLayer.Top
    WlrLayershell.namespace: "niriban-popup"
    WlrLayershell.keyboardFocus: wanted ? WlrKeyboardFocus.OnDemand : WlrKeyboardFocus.None
    color: "transparent"
    visible: wanted || fade.running

    // Bar and popup windows share x: both span the screen's full width.
    onWantedChanged: if (wanted && anchorItem) anchorX = anchorItem.mapToItem(null, anchorItem.width / 2, 0).x

    MouseArea {
        anchors.fill: parent
        onClicked: if (root.wanted) Ui.popup = ""
    }

    Glass {
        id: glass
        width: root.contentWidth
        height: body.childrenRect.height + Theme.pad * 2
        x: Math.max(Theme.px(10), Math.min(root.width - width - Theme.px(10), root.anchorX - width / 2))
        y: root.top ? Theme.px(10) : root.height - height - Theme.px(10)
        color: Theme.panelStrong
        opacity: root.wanted ? 1 : 0
        scale: root.wanted ? 1 : 0.96
        transformOrigin: root.top ? Item.Top : Item.Bottom
        Behavior on opacity { NumberAnimation { id: fade; duration: Theme.fast } }
        Behavior on scale { NumberAnimation { duration: Theme.normal; easing.type: Easing.OutCubic } }

        MouseArea { anchors.fill: parent }   // clicks on the glass never reach the closer behind it
        focus: root.wanted
        Keys.onEscapePressed: Ui.popup = ""

        Item {
            id: body
            x: Theme.pad
            y: Theme.pad
            width: root.contentWidth - Theme.pad * 2
        }
    }
}
