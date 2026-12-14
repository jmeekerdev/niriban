pragma Singleton
import Quickshell
import Quickshell.Networking
import QtQuick
import "../lib/network.mjs" as N

// NetworkManager devices through Quickshell.Networking: Wi-Fi and Ethernet state, icons and actions.
Singleton {
    id: root

    readonly property var devices: Networking.devices.values
    readonly property var wifi: devices.find(d => d.type === DeviceType.Wifi) ?? null
    readonly property var wired: devices.filter(d => d.type === DeviceType.Wired)
    readonly property var wiredUp: wired.find(d => d.connected) ?? null
    // Found without sorting: busy places have hundreds of access points whose signal changes constantly.
    readonly property var activeWifi: wifi ? wifi.networks.values.find(n => n.connected) ?? null : null
    readonly property bool wifiOn: Networking.wifiEnabled
    readonly property bool online: !!wiredUp || !!activeWifi
    readonly property bool limited: online && Networking.connectivity !== NetworkConnectivity.Full && Networking.connectivity !== NetworkConnectivity.Unknown

    function bars(strength) {
        const s = strength > 1 ? strength / 100 : strength;
        return s > 0.7 ? 3 : s > 0.45 ? 2 : s > 0.2 ? 1 : 0;
    }

    readonly property string icon: wiredUp ? "ethernet"
        : activeWifi ? "wifi-" + bars(activeWifi.signalStrength)
        : wifi && wifiOn ? "wifi-0"
        : wifi ? "wifi-off" : "net-off"

    readonly property string summary: wiredUp ? "Ethernet" + (wiredUp.linkSpeed ? ` · ${wiredUp.linkSpeed} Mb/s` : "")
        : activeWifi ? activeWifi.name
        : wifi && !wifiOn ? "Wi-Fi off" : "Disconnected"

    function setWifi(on) { Networking.wifiEnabled = on; }
    // The popup's list: refreshed every 2s while it is open, and replaced only when its networks change.
    // Emptied on close: networks destroyed meanwhile would crash a new bar's Repeater built from it.
    property var shown: []
    readonly property bool listing: Ui.popup === "network"
    onListingChanged: {
        if (wifi) wifi.scannerEnabled = listing;
        if (!listing) shown = [];
    }
    function refreshShown() {
        const list = wifi ? N.pickNetworks([...wifi.networks.values], 25) : [];
        if (!N.sameNetworks(list, shown)) shown = list;
    }
    Timer {
        interval: 2000
        running: root.listing
        repeat: true
        triggeredOnStart: true
        onTriggered: root.refreshShown()
    }
    // Access points come and go; drop vanished ones before their rows read them.
    Connections {
        target: root.listing ? root.wifi?.networks ?? null : null
        function onValuesChanged() { root.refreshShown(); }
    }

    function secured(n) { return !!n && n.security !== WifiSecurityType.Open && n.security !== WifiSecurityType.Unknown; }
}
