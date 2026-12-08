import Quickshell.Services.UPower
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// Battery details and the power profile switch.
Card {
    id: root
    title: "Power"
    readonly property var dev: UPower.displayDevice
    readonly property bool battery: dev && dev.isLaptopBattery && dev.isPresent
    readonly property real pct: battery ? (dev.percentage > 1 ? dev.percentage / 100 : dev.percentage) : 0

    function hm(s) { const m = Math.round(s / 60); return m >= 60 ? `${Math.floor(m / 60)}h ${m % 60}m` : `${m}m`; }

    RowLayout {
        Layout.fillWidth: true
        visible: root.battery
        Txt { text: Math.round(root.pct * 100) + "%"; font.pixelSize: Theme.fontXl; font.weight: Font.Bold }
        Txt {
            Layout.fillWidth: true
            text: !root.battery ? "" : root.dev.state === UPowerDeviceState.Charging ? (root.dev.timeToFull > 0 && root.dev.timeToFull < 172800 ? root.hm(root.dev.timeToFull) + " to full" : "Charging")
                : root.dev.state === UPowerDeviceState.FullyCharged ? "Fully charged"
                : root.dev.timeToEmpty > 0 && root.dev.timeToEmpty < 172800 ? root.hm(root.dev.timeToEmpty) + " left" : "On battery"
            color: Theme.subtext
            font.pixelSize: Theme.fontSm
        }
    }
    RowLayout {
        Layout.fillWidth: true
        spacing: Theme.px(6)
        Repeater {
            model: [
                { name: "Saver", p: PowerProfile.PowerSaver, icon: "moon" },
                { name: "Balanced", p: PowerProfile.Balanced, icon: "layers" },
                { name: "Performance", p: PowerProfile.Performance, icon: "bolt" },
            ].filter(x => x.p !== PowerProfile.Performance || PowerProfiles.hasPerformanceProfile)
            IconButton {
                required property var modelData
                Layout.fillWidth: true
                icon: modelData.icon
                label: modelData.name
                active: PowerProfiles.profile === modelData.p
                onClicked: PowerProfiles.profile = modelData.p
            }
        }
    }
}
