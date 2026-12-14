import QtQuick
import QtQuick.Layouts
import Quickshell
import qs.services
import qs.components
import qs.modules.notifications

// Quick toggles, sliders, media, power, the notification history and a calendar, in the order the user dragged them.
Reorder {
    defaults: ["tiles", "sliders", "media", "power", "notifications", "calendar"]
    cards: ({ tiles: cTiles, sliders: cSliders, media: cMedia, power: cPower, notifications: cNotifications, calendar: cCalendar })
    saved: Settings.s.systemOrder
    onReordered: o => Settings.s.systemOrder = o

    Component {
        id: cTiles
        GridLayout {
            Layout.fillWidth: true
            columns: 2
            rowSpacing: Theme.px(8)
            columnSpacing: Theme.px(8)
            QuickTile {
                icon: Network.wifiOn ? Network.activeWifi ? "wifi-" + Network.bars(Network.activeWifi.signalStrength) : "wifi-0" : "wifi-off"
                title: "Wi-Fi"
                subtitle: !Network.wifiOn ? "Off" : Network.activeWifi?.name ?? "Not connected"
                on: Network.wifiOn
                visible: Network.wifi !== null
                onClicked: Network.setWifi(!Network.wifiOn)
            }
            QuickTile {
                icon: Network.wiredUp ? "ethernet" : "net-off"
                title: "Ethernet"
                subtitle: Network.wiredUp ? (Network.wiredUp.linkSpeed ? Network.wiredUp.linkSpeed + " Mb/s" : "Connected") : Network.wired.length ? "Unplugged" : "No adapter"
                on: !!Network.wiredUp
            }
            QuickTile {
                icon: Settings.s.dnd ? "bell-off" : "bell"
                title: "Do not disturb"
                subtitle: Settings.s.dnd ? "Only critical" : "Off"
                on: Settings.s.dnd
                onClicked: Settings.s.dnd = !Settings.s.dnd
            }
            QuickTile {
                icon: "coffee"
                title: "Stay awake"
                subtitle: Session.caffeine ? "No idle lock" : "Off"
                on: Session.caffeine
                onClicked: Session.caffeine = !Session.caffeine
            }
            QuickTile {
                icon: "palette"
                title: "Theme"
                subtitle: Settings.s.theme
                onClicked: {
                    const n = Theme.names;
                    Settings.s.theme = n[(n.indexOf(Settings.s.theme) + 1) % n.length];
                }
                onRightClicked: Ui.settingsOpen = true
            }
            QuickTile {
                icon: "lock"
                title: "Lock"
                subtitle: "Super+L"
                onClicked: { Ui.drawerOpen = false; Session.lock(); }
            }
        }
    }

    Component {
        id: cSliders
        Card {
            Slider { Layout.fillWidth: true; icon: Audio.icon; value: Audio.muted ? 0 : Audio.volume; onMoved: v => Audio.setVolume(v); onIconClicked: Audio.toggleMute() }
            Slider { Layout.fillWidth: true; visible: Audio.source !== null; icon: Audio.micMuted ? "mic-off" : "mic"; fill: Theme.accent2; value: Audio.micMuted ? 0 : Audio.micVolume; onMoved: v => Audio.setMic(v); onIconClicked: Audio.toggleMic() }
            Slider { Layout.fillWidth: true; visible: Brightness.available; icon: "sun"; fill: Theme.warn; value: Brightness.value; onMoved: v => Brightness.set(v) }
        }
    }

    Component { id: cMedia; MediaCard {} }

    Component { id: cPower; PowerCard {} }

    Component {
        id: cNotifications
        Card {
            title: "Notifications"
            headerExtra: IconButton {
                visible: Notifs.history.length > 0
                icon: "trash"
                iconSize: Theme.px(14)
                implicitHeight: Theme.px(24)
                onClicked: Notifs.clearAll()
            }
            Repeater {
                model: ScriptModel { values: Notifs.history.slice(0, 30); objectProp: "key" }
                NotificationCard {
                    required property var modelData
                    Layout.fillWidth: true
                    entry: modelData
                    compact: true
                    shadow: false
                    onClosed: Notifs.close(modelData)
                }
            }
            Txt { visible: Notifs.history.length === 0; text: "All caught up"; color: Theme.muted; font.pixelSize: Theme.fontSm }
        }
    }

    Component {
        id: cCalendar
        Card {
            SystemClock { id: clock; precision: SystemClock.Hours }
            Calendar {
                Layout.fillWidth: true
                today: clock.date
                active: Ui.drawerOpen && Ui.drawerTab === "system"
                onOpened: Ui.drawerOpen = false
            }
        }
    }
}
