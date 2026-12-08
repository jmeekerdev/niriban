import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.services
import qs.components

// Network status icon; the popup lists Ethernet devices and Wi-Fi networks, with connect, password and forget.
IconButton {
    id: btn
    property var screen
    property var barWindow
    icon: Network.icon
    iconColor: Network.limited ? Theme.warn : Network.online ? Theme.text : Theme.muted
    active: pop.wanted
    onClicked: Ui.togglePopup("network", screen)

    BarPopup {
        id: pop
        name: "network"
        screen: btn.screen
        barWindow: btn.barWindow
        anchorItem: btn
        contentWidth: Theme.px(360)
        onWantedChanged: Network.scan(wanted)

        ColumnLayout {
            width: parent.width
            spacing: Theme.px(6)

            RowLayout {
                Layout.fillWidth: true
                Txt { text: "Network"; font.pixelSize: Theme.fontLg; font.weight: Font.Bold; Layout.fillWidth: true }
                Txt { text: Network.limited ? "Limited" : ""; color: Theme.warn; font.pixelSize: Theme.fontSm }
            }

            Repeater {
                model: Network.wired
                ListRow {
                    required property var modelData
                    Layout.fillWidth: true
                    icon: modelData.connected ? "ethernet" : "net-off"
                    title: "Ethernet · " + modelData.name
                    subtitle: modelData.connected ? (modelData.linkSpeed ? modelData.linkSpeed + " Mb/s" : "Connected") + (modelData.address ? " · " + modelData.address : "")
                                                  : modelData.hasLink ? "Cable in, not connected" : "No cable"
                    selected: modelData.connected
                    IconButton {
                        visible: modelData.connected
                        icon: "x"
                        iconSize: Theme.px(14)
                        implicitHeight: Theme.px(26)
                        onClicked: modelData.disconnect()
                    }
                }
            }

            RowLayout {
                Layout.fillWidth: true
                Layout.topMargin: Theme.px(4)
                visible: Network.wifi !== null
                SectionLabel { text: "Wi-Fi"; Layout.fillWidth: true }
                Toggle {
                    checked: Network.wifiOn
                    onToggled: v => Network.setWifi(v)
                }
            }

            Flickable {
                Layout.fillWidth: true
                Layout.preferredHeight: Math.min(contentHeight, Theme.px(320))
                visible: Network.wifi !== null && Network.wifiOn
                contentHeight: nets.implicitHeight
                clip: true
                boundsBehavior: Flickable.StopAtBounds
                ColumnLayout {
                    id: nets
                    width: parent.width
                    spacing: Theme.px(2)
                    Repeater {
                        model: Network.networks.filter(n => n.name)
                        WifiRow { required property var modelData; network: modelData; Layout.fillWidth: true }
                    }
                }
            }
            Txt {
                visible: Network.wifi !== null && Network.wifiOn && Network.networks.length === 0
                text: "Scanning…"
                color: Theme.muted
                font.pixelSize: Theme.fontSm
            }
        }
    }

    component WifiRow: ColumnLayout {
        id: row
        property var network
        property bool asking: false
        spacing: Theme.px(4)

        ListRow {
            Layout.fillWidth: true
            icon: "wifi-" + Network.bars(row.network.signalStrength)
            title: row.network.name
            subtitle: row.network.connected ? "Connected" : row.network.stateChanging ? "Connecting…" : row.network.known ? "Saved" : Network.secured(row.network) ? "Secured" : "Open"
            selected: row.network.connected
            onClicked: {
                if (row.network.connected) return;
                if (row.network.known || !Network.secured(row.network)) row.network.connect();
                else row.asking = !row.asking;
            }
            Icon {
                visible: Network.secured(row.network)
                name: "lock"
                size: Theme.px(13)
                color: Theme.muted
                anchors.verticalCenter: parent.verticalCenter
            }
            IconButton {
                visible: row.network.connected
                icon: "x"
                iconSize: Theme.px(14)
                implicitHeight: Theme.px(26)
                onClicked: row.network.disconnect()
            }
            IconButton {
                visible: row.network.known && !row.network.connected
                icon: "trash"
                iconSize: Theme.px(14)
                implicitHeight: Theme.px(26)
                onClicked: row.network.forget()
            }
        }
        Connections {
            target: row.network
            function onConnectionFailed(reason) { row.asking = Network.secured(row.network); }
        }
        RowLayout {
            visible: row.asking
            Layout.fillWidth: true
            Layout.leftMargin: Theme.px(10)
            Layout.rightMargin: Theme.px(10)
            TextField {
                id: psk
                Layout.fillWidth: true
                placeholderText: "Password"
                echoMode: TextInput.Password
                color: Theme.text
                font.family: Theme.font
                background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: psk.activeFocus ? Theme.accent : Theme.line }
                onAccepted: { row.network.connectWithPsk(text); text = ""; row.asking = false; }
            }
            IconButton {
                icon: "check"
                active: true
                onClicked: psk.accepted()
            }
        }
    }
}
