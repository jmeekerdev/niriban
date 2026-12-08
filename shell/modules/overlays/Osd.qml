import Quickshell
import Quickshell.Wayland
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// Volume and brightness feedback: a capsule near the bottom of the focused monitor.
PanelWindow {
    id: root
    required property var modelData
    screen: modelData
    property string kind: ""
    property bool showing: false
    visible: Ui.isFocused(modelData) && (showing || fade.running)

    anchors.bottom: true
    margins.bottom: Theme.px(80)
    implicitWidth: Theme.px(300)
    implicitHeight: Theme.px(60)
    exclusionMode: ExclusionMode.Ignore
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "niriban-osd"
    color: "transparent"
    mask: Region {}

    function show(k) { kind = k; showing = true; hide.restart(); }
    Timer { id: hide; interval: 1400; onTriggered: root.showing = false }
    Connections { target: Audio; function onChanged() { root.show("volume"); } }
    Connections { target: Brightness; function onChanged() { root.show("brightness"); } }

    readonly property real value: kind === "brightness" ? Brightness.value : Audio.muted ? 0 : Audio.volume

    Glass {
        anchors.fill: parent
        anchors.margins: Theme.px(6)
        radius: height / 2
        color: Theme.panelStrong
        opacity: root.showing ? 1 : 0
        Behavior on opacity { NumberAnimation { id: fade; duration: Theme.normal } }

        RowLayout {
            anchors.fill: parent
            anchors.leftMargin: Theme.px(16)
            anchors.rightMargin: Theme.px(18)
            spacing: Theme.px(12)
            Icon { name: root.kind === "brightness" ? "sun" : Audio.icon; color: Theme.accent; size: Theme.px(20) }
            Rectangle {
                Layout.fillWidth: true
                implicitHeight: Theme.px(8)
                radius: height / 2
                color: Theme.alpha(Theme.muted, 0.25)
                Rectangle {
                    height: parent.height
                    radius: height / 2
                    width: parent.width * Math.min(1, root.value)
                    gradient: Gradient {
                        orientation: Gradient.Horizontal
                        GradientStop { position: 0; color: Theme.accent }
                        GradientStop { position: 1; color: Theme.grad }
                    }
                    Behavior on width { NumberAnimation { duration: Theme.fast } }
                }
            }
            Txt { text: Math.round(root.value * 100); font.family: Theme.mono; font.pixelSize: Theme.fontSm; Layout.preferredWidth: Theme.px(28); horizontalAlignment: Text.AlignRight }
        }
    }
}
