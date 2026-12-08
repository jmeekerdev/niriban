import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import Quickshell.Services.Pipewire

// Volume icon: scroll to change, right-click to mute; the popup has sliders and output/input pickers.
IconButton {
    id: btn
    property var screen
    property var barWindow
    icon: Audio.icon
    label: Audio.muted ? "" : Math.round(Audio.volume * 100) + "%"
    iconColor: Audio.muted ? Theme.muted : Theme.text
    active: pop.wanted
    onClicked: Ui.togglePopup("audio", screen)
    onRightClicked: Audio.toggleMute()
    onWheel: e => Audio.nudge(e.angleDelta.y > 0 ? 0.05 : -0.05)

    BarPopup {
        id: pop
        name: "audio"
        screen: btn.screen
        barWindow: btn.barWindow
        anchorItem: btn

        ColumnLayout {
            width: parent.width
            spacing: Theme.px(8)
            Txt { text: "Sound"; font.pixelSize: Theme.fontLg; font.weight: Font.Bold }
            Slider {
                Layout.fillWidth: true
                icon: Audio.icon
                value: Audio.muted ? 0 : Audio.volume
                onMoved: v => Audio.setVolume(v)
                onIconClicked: Audio.toggleMute()
            }
            Slider {
                Layout.fillWidth: true
                visible: Audio.source !== null
                icon: Audio.micMuted ? "mic-off" : "mic"
                fill: Theme.accent2
                value: Audio.micMuted ? 0 : Audio.micVolume
                onMoved: v => Audio.setMic(v)
                onIconClicked: Audio.toggleMic()
            }
            Slider {
                Layout.fillWidth: true
                visible: Brightness.available
                icon: "sun"
                fill: Theme.warn
                value: Brightness.value
                onMoved: v => Brightness.set(v)
            }
            SectionLabel { text: "Output"; Layout.topMargin: Theme.px(4) }
            Repeater {
                model: Audio.sinks
                ListRow {
                    required property var modelData
                    Layout.fillWidth: true
                    icon: "vol-high"
                    title: Audio.nodeName(modelData)
                    selected: Audio.sink === modelData
                    onClicked: Pipewire.preferredDefaultAudioSink = modelData
                }
            }
            SectionLabel { text: "Input"; visible: Audio.sources.length > 0; Layout.topMargin: Theme.px(4) }
            Repeater {
                model: Audio.sources
                ListRow {
                    required property var modelData
                    Layout.fillWidth: true
                    icon: "mic"
                    title: Audio.nodeName(modelData)
                    selected: Audio.source === modelData
                    onClicked: Pipewire.preferredDefaultAudioSource = modelData
                }
            }
        }
    }
}
