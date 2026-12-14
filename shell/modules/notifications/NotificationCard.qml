import Quickshell
import Quickshell.Widgets
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// One notification: app icon or image, summary, body, actions; reminders get the accent treatment.
Glass {
    id: root
    property var entry
    property bool compact: false
    signal closed()

    readonly property bool reminder: entry?.local ?? false
    readonly property color tone: entry?.critical ? Theme.bad : reminder ? Theme.accent : Theme.accent2
    color: Theme.panelStrong
    borderColor: entry?.critical ? Theme.alpha(Theme.bad, 0.7) : Theme.line
    implicitHeight: col.implicitHeight + Theme.pad * 2

    // Coloured edge marks the kind at a glance.
    Rectangle {
        x: 0
        y: Theme.px(12)
        width: Theme.px(3)
        height: parent.height - Theme.px(24)
        radius: width / 2
        color: root.tone
    }

    ColumnLayout {
        id: col
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.top: parent.top
        anchors.margins: Theme.pad
        spacing: Theme.px(6)

        RowLayout {
            Layout.fillWidth: true
            spacing: Theme.px(10)
            Rectangle {
                Layout.alignment: Qt.AlignTop
                implicitWidth: Theme.px(root.compact ? 30 : 38)
                implicitHeight: implicitWidth
                radius: Theme.radiusSm
                color: Theme.alpha(root.tone, 0.16)
                IconImage {
                    id: img
                    anchors.fill: parent
                    anchors.margins: root.entry?.image ? 0 : Theme.px(6)
                    source: root.entry?.image || (root.entry?.appIcon ? Quickshell.iconPath(root.entry.appIcon, true) : "")
                    visible: source != ""
                }
                Icon {
                    anchors.centerIn: parent
                    visible: !img.visible
                    name: root.entry?.icon ?? "bell"
                    color: root.tone
                }
            }
            ColumnLayout {
                Layout.fillWidth: true
                spacing: Theme.px(2)
                RowLayout {
                    Layout.fillWidth: true
                    Txt {
                        Layout.fillWidth: true
                        text: root.entry?.appName ?? ""
                        color: Theme.muted
                        font.pixelSize: Theme.fontXs
                    }
                    Txt {
                        text: root.entry ? Qt.formatTime(root.entry.time, Settings.s.clock24 ? "HH:mm" : "h:mm AP") : ""
                        color: Theme.muted
                        font.pixelSize: Theme.fontXs
                    }
                    IconButton {
                        icon: "x"
                        iconSize: Theme.px(13)
                        implicitHeight: Theme.px(22)
                        onClicked: root.closed()
                    }
                }
                Txt {
                    Layout.fillWidth: true
                    text: root.entry?.summary ?? ""
                    font.weight: Font.DemiBold
                    wrapMode: Text.Wrap
                    maximumLineCount: 2
                }
                Txt {
                    Layout.fillWidth: true
                    visible: text !== ""
                    text: root.entry?.body ?? ""
                    textFormat: root.reminder ? Text.PlainText : Text.StyledText
                    color: Theme.subtext
                    font.pixelSize: Theme.fontSm
                    wrapMode: Text.Wrap
                    maximumLineCount: root.compact ? 2 : 5
                    onLinkActivated: link => Qt.openUrlExternally(link)
                }
            }
        }
        Flow {
            Layout.fillWidth: true
            Layout.leftMargin: Theme.px(root.compact ? 40 : 48)
            visible: (root.entry?.actions?.length ?? 0) > 0
            spacing: Theme.px(6)
            Repeater {
                model: root.entry?.actions ?? []
                Rectangle {
                    required property var modelData
                    implicitHeight: Theme.px(28)
                    implicitWidth: t.implicitWidth + Theme.px(22)
                    radius: height / 2
                    color: am.containsMouse ? Theme.alpha(root.tone, 0.3) : Theme.alpha(root.tone, 0.16)
                    Txt {
                        id: t
                        anchors.centerIn: parent
                        text: modelData.text
                        color: root.tone
                        font.pixelSize: Theme.fontSm
                        font.weight: Font.DemiBold
                    }
                    MouseArea {
                        id: am
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        // The action can close the notification and destroy this card, leaving nothing to close.
                        onClicked: { const card = root; modelData.run(); if (card) card.closed(); }
                    }
                }
            }
        }
    }
}
