import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// Lock, suspend, log out, reboot, power off and restart the shell; destructive ones ask for a second press.
Overlay {
    id: root
    open: Ui.powerOpen
    onDismissed: Ui.powerOpen = false
    onShownChanged: { armed = ""; if (shown) grid.forceActiveFocus(); }
    property string armed: ""
    property int sel: 0

    readonly property var items: [
        { key: "lock", label: "Lock", icon: "lock", hint: "L", tone: Theme.accent, run: () => Session.lock() },
        { key: "suspend", label: "Suspend", icon: "moon", hint: "S", tone: Theme.info, run: () => Session.suspend() },
        { key: "logout", label: "Log out", icon: "logout", hint: "E", tone: Theme.warn, confirm: true, run: () => Session.logout() },
        { key: "reboot", label: "Reboot", icon: "reboot", hint: "R", tone: Theme.warn, confirm: true, run: () => Session.reboot() },
        { key: "poweroff", label: "Power off", icon: "power", hint: "P", tone: Theme.bad, confirm: true, run: () => Session.poweroff() },
        { key: "shell", label: "Restart shell", icon: "refresh", hint: "Q", tone: Theme.accent2, run: () => Session.restartShell() },
    ]

    function trigger(i) {
        const it = items[i];
        sel = i;
        if (it.confirm && armed !== it.key) {
            armed = it.key;
            disarm.restart();
            return;
        }
        Ui.powerOpen = false;
        it.run();
    }
    Timer { id: disarm; interval: 3000; onTriggered: root.armed = "" }

    ColumnLayout {
        anchors.centerIn: parent
        spacing: Theme.px(28)

        Txt {
            Layout.alignment: Qt.AlignHCenter
            text: root.armed ? "Press again to " + root.items.find(i => i.key === root.armed).label.toLowerCase() : "See you soon"
            font.pixelSize: Theme.fontXl
            font.weight: Font.Bold
            color: root.armed ? Theme.warn : Theme.text
        }

        GridLayout {
            id: grid
            columns: 6
            columnSpacing: Theme.px(16)
            focus: true
            Keys.onPressed: e => {
                const k = e.text.toUpperCase();
                const i = root.items.findIndex(it => it.hint === k);
                if (i >= 0) root.trigger(i);
                else if (e.key === Qt.Key_Left) root.sel = (root.sel + root.items.length - 1) % root.items.length;
                else if (e.key === Qt.Key_Right || e.key === Qt.Key_Tab) root.sel = (root.sel + 1) % root.items.length;
                else if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter || e.key === Qt.Key_Space) root.trigger(root.sel);
                else if (e.key === Qt.Key_Escape) Ui.powerOpen = false;
                else return;
                e.accepted = true;
            }

            Repeater {
                model: root.items
                Glass {
                    id: tile
                    required property var modelData
                    required property int index
                    readonly property bool hot: ma.containsMouse || root.sel === index
                    readonly property bool isArmed: root.armed === modelData.key
                    implicitWidth: Theme.px(132)
                    implicitHeight: Theme.px(150)
                    color: isArmed ? Theme.alpha(modelData.tone, 0.3) : hot ? Theme.hover : Theme.panelStrong
                    borderColor: hot || isArmed ? modelData.tone : Theme.line
                    scale: ma.pressed ? 0.95 : hot ? 1.04 : 1
                    Behavior on scale { NumberAnimation { duration: Theme.fast; easing.type: Easing.OutCubic } }

                    ColumnLayout {
                        anchors.centerIn: parent
                        spacing: Theme.px(12)
                        Rectangle {
                            Layout.alignment: Qt.AlignHCenter
                            implicitWidth: Theme.px(60)
                            implicitHeight: Theme.px(60)
                            radius: width / 2
                            color: Theme.alpha(tile.modelData.tone, tile.hot ? 0.28 : 0.16)
                            Icon { anchors.centerIn: parent; name: tile.modelData.icon; size: Theme.px(28); stroke: 2; color: tile.modelData.tone }
                        }
                        Txt { Layout.alignment: Qt.AlignHCenter; text: tile.modelData.label; font.weight: Font.DemiBold }
                        Rectangle {
                            Layout.alignment: Qt.AlignHCenter
                            implicitWidth: Theme.px(22)
                            implicitHeight: Theme.px(20)
                            radius: Theme.px(5)
                            color: Theme.alpha(Theme.muted, 0.2)
                            Txt { anchors.centerIn: parent; text: tile.modelData.hint; font.family: Theme.mono; font.pixelSize: Theme.fontXs; color: Theme.subtext }
                        }
                    }
                    MouseArea {
                        id: ma
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: root.trigger(tile.index)
                    }
                }
            }
        }

        // niriban's day so far, a last glance before stepping away.
        Txt {
            Layout.alignment: Qt.AlignHCenter
            visible: Niriban.connected
            text: "Tracked today: " + Math.floor(Niriban.trackedSec / 3600) + "h " + String(Math.floor(Niriban.trackedSec / 60) % 60).padStart(2, "0") + "m"
            color: Theme.subtext
            font.pixelSize: Theme.fontSm
        }
    }
}
