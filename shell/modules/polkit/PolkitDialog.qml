import Quickshell
import Quickshell.Services.Polkit
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.services
import qs.components

// Polkit authentication agent: asks for your password when an app needs admin rights.
Scope {
    id: root

    PolkitAgent { id: agent }
    readonly property var flow: agent.flow

    Variants {
        model: Quickshell.screens
        Overlay {
            id: dialog
            open: agent.isActive && root.flow !== null
            dim: 0.6
            onDismissed: root.flow?.cancelAuthenticationRequest()
            onShownChanged: if (shown) pw.forceActiveFocus()

            Glass {
                anchors.centerIn: parent
                width: Theme.px(440)
                height: col.implicitHeight + Theme.pad * 2 + Theme.px(8)
                color: Theme.panelStrong
                MouseArea { anchors.fill: parent }

                ColumnLayout {
                    id: col
                    x: Theme.pad + Theme.px(4)
                    y: Theme.pad + Theme.px(4)
                    width: parent.width - (Theme.pad + Theme.px(4)) * 2
                    spacing: Theme.px(12)

                    RowLayout {
                        spacing: Theme.px(12)
                        Rectangle {
                            implicitWidth: Theme.px(44)
                            implicitHeight: Theme.px(44)
                            radius: width / 2
                            color: Theme.alpha(Theme.warn, 0.18)
                            Icon { anchors.centerIn: parent; name: "lock"; color: Theme.warn; size: Theme.px(22) }
                        }
                        ColumnLayout {
                            Layout.fillWidth: true
                            spacing: 0
                            Txt { text: "Authentication required"; font.pixelSize: Theme.fontLg; font.weight: Font.Bold }
                            Txt { Layout.fillWidth: true; text: root.flow?.actionId ?? ""; color: Theme.muted; font.pixelSize: Theme.fontXs; font.family: Theme.mono }
                        }
                    }
                    Txt {
                        Layout.fillWidth: true
                        text: root.flow?.message ?? ""
                        wrapMode: Text.Wrap
                        color: Theme.subtext
                    }
                    TextField {
                        id: pw
                        Layout.fillWidth: true
                        placeholderText: root.flow?.inputPrompt || "Password"
                        placeholderTextColor: Theme.muted
                        echoMode: root.flow?.responseVisible ? TextInput.Normal : TextInput.Password
                        color: Theme.text
                        font.family: Theme.font
                        font.pixelSize: Theme.fontMd
                        padding: Theme.px(12)
                        background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: pw.activeFocus ? Theme.accent : Theme.line }
                        onAccepted: { root.flow.submit(text); text = ""; }
                    }
                    Txt {
                        Layout.fillWidth: true
                        visible: text !== ""
                        text: root.flow?.failed ? "That didn't work. Try again." : root.flow?.supplementaryMessage ?? ""
                        color: root.flow?.failed || root.flow?.supplementaryIsError ? Theme.bad : Theme.subtext
                        font.pixelSize: Theme.fontSm
                        wrapMode: Text.Wrap
                    }
                    RowLayout {
                        Layout.fillWidth: true
                        Item { Layout.fillWidth: true }
                        IconButton { icon: "x"; label: "Cancel"; onClicked: root.flow.cancelAuthenticationRequest() }
                        IconButton { icon: "check"; label: "Authenticate"; active: true; onClicked: pw.accepted() }
                    }
                }
            }
        }
    }
}
