pragma Singleton
import Quickshell
import Quickshell.Networking
import QtQuick

// NetworkManager devices through Quickshell.Networking: Wi-Fi and Ethernet state, icons and actions.
Singleton {
    id: root

    readonly property var devices: Networking.devices.values
    readonly property var wifi: devices.find(d => d.type === DeviceType.Wifi) ?? null
    readonly property var wired: devices.filter(d => d.type === DeviceType.Wired)
    readonly property var wiredUp: wired.find(d => d.connected) ?? null
    readonly property var networks: wifi ? [...wifi.networks.values].sort((a, b) => (b.connected - a.connected) || (b.known - a.known) || (b.signalStrength - a.signalStrength)) : []
    readonly property var activeWifi: networks.find(n => n.connected) ?? null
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
    function scan(on) { if (wifi) wifi.scannerEnabled = on; }
    function secured(n) { return n.security !== WifiSecurityType.Open && n.security !== WifiSecurityType.Unknown; }
}
