import Quickshell
import Quickshell.Wayland
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/nudge.mjs" as N

// niriban's questions, centred under the bar of the focused monitor; each answers in one click.
PanelWindow {
    id: root
    required property var modelData
    screen: modelData
    visible: Ui.isFocused(modelData) && !Settings.s.dnd && Niriban.prompts.length > 0
    readonly property bool top: Settings.s.barPosition !== "bottom"
    readonly property string hm: Settings.s.clock24 ? "HH:mm" : "h:mm AP"

    anchors { top: root.top; bottom: !root.top }
    margins.top: top ? Theme.barHeight + Theme.barMargin + Theme.px(8) : 0
    margins.bottom: top ? 0 : Theme.barHeight + Theme.barMargin + Theme.px(8)
    implicitWidth: Theme.px(460)
    implicitHeight: stack.implicitHeight + Theme.px(20)
    exclusionMode: ExclusionMode.Ignore
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.namespace: "niriban-nudges"
    color: "transparent"

    ColumnLayout {
        id: stack
        width: parent.width - Theme.px(20)
        x: Theme.px(10)
        y: Theme.px(10)
        spacing: Theme.px(8)

        Repeater {
            model: ScriptModel { values: Niriban.prompts; objectProp: "id" }
            Glass {
                id: card
                required property var modelData
                readonly property var view: N.promptView(modelData, iso => Qt.formatTime(new Date(iso), root.hm))
                Layout.fillWidth: true
                color: Theme.panelStrong
                implicitHeight: col.implicitHeight + Theme.pad * 2

                ColumnLayout {
                    id: col
                    anchors { left: parent.left; right: parent.right; top: parent.top; margins: Theme.pad }
                    spacing: Theme.px(8)
                    RowLayout {
                        spacing: Theme.px(10)
                        Icon { name: card.view.icon; color: Theme.accent }
                        ColumnLayout {
                            Layout.fillWidth: true
                            spacing: 0
                            Txt { text: card.view.title; font.weight: Font.DemiBold }
                            Txt { Layout.fillWidth: true; text: card.view.body; color: Theme.muted; font.pixelSize: Theme.fontSm; wrapMode: Text.Wrap }
                        }
                    }
                    Flow {
                        Layout.fillWidth: true
                        spacing: Theme.px(6)
                        Repeater {
                            model: card.view.choices
                            IconButton {
                                required property var modelData
                                required property int index
                                active: index === 0
                                icon: modelData.id === "review" ? "list" : modelData.id === "break" ? "coffee" : modelData.id === "ignore" ? "x" : modelData.id === "meeting" ? "video" : modelData.id === "people" ? "user" : "moon"
                                label: modelData.label
                                onClicked: Niriban.answer(card.modelData.id, modelData.id)
                            }
                        }
                    }
                    RowLayout {
                        visible: card.view.resume !== null
                        Layout.fillWidth: true
                        Txt { Layout.fillWidth: true; text: card.view.resume?.text ?? ""; color: Theme.muted; font.pixelSize: Theme.fontXs; elide: Text.ElideRight }
                        IconButton {
                            visible: (card.view.resume?.key ?? "") !== ""
                            icon: "play"
                            label: "Resume"
                            tip: "Go back to its workspace"
                            onClicked: Jira.open(card.view.resume.key)
                        }
                    }
                }
            }
        }
    }
}
