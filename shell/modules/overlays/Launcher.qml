import Quickshell
import Quickshell.Widgets
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.services
import qs.components
import "../../lib/fuzzy.mjs" as Fz

// App launcher with fuzzy search; shell actions (Today, Lock, Settings…) are searchable too.
Overlay {
    id: root
    open: Ui.launcherOpen
    dim: 0.4
    onDismissed: Ui.launcherOpen = false
    onShownChanged: if (shown) { search.text = ""; list.currentIndex = 0; search.forceActiveFocus(); }

    readonly property var shellActions: [
        { name: "Today", comment: "niriban: where today's time went", icon: "target", run: () => Ui.toggleDrawer("today") },
        { name: "Lock screen", comment: "Lock now", icon: "lock", run: () => Session.lock() },
        { name: "Shell settings", comment: "Theme, bar, reminders, displays", icon: "sliders", run: () => Ui.settingsOpen = true },
        { name: "Power menu", comment: "Suspend, reboot, power off", icon: "power", run: () => Ui.powerOpen = true },
        { name: "Do not disturb", comment: "Toggle notifications", icon: "bell-off", run: () => Settings.s.dnd = !Settings.s.dnd },
    ]
    readonly property var apps: DesktopEntries.applications.values.filter(a => !a.noDisplay)
    readonly property var results: {
        const q = search.text.trim();
        const all = apps.map(a => ({ name: a.name, comment: a.genericName || a.comment, appIcon: a.icon, entry: a }))
            .concat(shellActions.map(s => ({ name: s.name, comment: s.comment, icon: s.icon, run: s.run })));
        if (!q) return all.sort((a, b) => a.name.localeCompare(b.name)).slice(0, 60);
        return Fz.rank(q, all, r => r.name + " " + (r.comment ?? "") + " " + (r.entry?.keywords ?? "")).slice(0, 60);
    }

    function launch(r) {
        Ui.launcherOpen = false;
        if (r.entry) r.entry.execute();
        else r.run();
    }

    Glass {
        anchors.horizontalCenter: parent.horizontalCenter
        y: parent.height * 0.18
        width: Theme.px(620)
        height: Theme.px(520)
        color: Theme.panelStrong
        radius: Theme.radius + Theme.px(6)
        MouseArea { anchors.fill: parent }

        ColumnLayout {
            anchors.fill: parent
            anchors.margins: Theme.pad
            spacing: Theme.px(10)

            Rectangle {
                Layout.fillWidth: true
                implicitHeight: Theme.px(50)
                radius: Theme.radius
                color: Theme.card
                border.color: search.activeFocus ? Theme.accent : Theme.line
                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: Theme.px(16)
                    anchors.rightMargin: Theme.px(16)
                    spacing: Theme.px(12)
                    Icon { name: "search"; color: Theme.accent; size: Theme.px(20) }
                    TextField {
                        id: search
                        Layout.fillWidth: true
                        placeholderText: "Search apps and actions"
                        placeholderTextColor: Theme.muted
                        color: Theme.text
                        font.family: Theme.font
                        font.pixelSize: Theme.fontLg
                        background: null
                        onTextChanged: list.currentIndex = 0
                        Keys.onDownPressed: list.incrementCurrentIndex()
                        Keys.onUpPressed: list.decrementCurrentIndex()
                        Keys.onReturnPressed: if (root.results.length) root.launch(root.results[list.currentIndex])
                        Keys.onEnterPressed: if (root.results.length) root.launch(root.results[list.currentIndex])
                        Keys.onEscapePressed: Ui.launcherOpen = false
                    }
                }
            }

            ListView {
                id: list
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                model: root.results
                spacing: Theme.px(2)
                highlightMoveDuration: Theme.fast
                boundsBehavior: Flickable.StopAtBounds
                highlight: Rectangle {
                    radius: Theme.radiusSm
                    gradient: Gradient {
                        orientation: Gradient.Horizontal
                        GradientStop { position: 0; color: Theme.alpha(Theme.accent, 0.28) }
                        GradientStop { position: 1; color: Theme.alpha(Theme.accent2, 0.12) }
                    }
                }
                delegate: Item {
                    id: row
                    required property var modelData
                    required property int index
                    width: list.width
                    height: Theme.px(50)
                    RowLayout {
                        anchors.fill: parent
                        anchors.leftMargin: Theme.px(12)
                        anchors.rightMargin: Theme.px(12)
                        spacing: Theme.px(12)
                        Item {
                            implicitWidth: Theme.px(32)
                            implicitHeight: Theme.px(32)
                            IconImage {
                                id: appIcon
                                anchors.fill: parent
                                source: row.modelData.appIcon ? Quickshell.iconPath(row.modelData.appIcon, true) : ""
                                visible: source != ""
                            }
                            Rectangle {
                                anchors.fill: parent
                                visible: !appIcon.visible
                                radius: Theme.radiusSm
                                color: Theme.alpha(row.modelData.icon ? Theme.accent2 : Theme.accent, 0.18)
                                Icon { anchors.centerIn: parent; name: row.modelData.icon ?? "apps"; color: row.modelData.icon ? Theme.accent2 : Theme.accent }
                            }
                        }
                        ColumnLayout {
                            Layout.fillWidth: true
                            spacing: 0
                            Txt { Layout.fillWidth: true; text: row.modelData.name; font.weight: Font.DemiBold }
                            Txt { Layout.fillWidth: true; visible: text !== ""; text: row.modelData.comment ?? ""; color: Theme.muted; font.pixelSize: Theme.fontXs }
                        }
                        Txt { visible: row.index === list.currentIndex; text: "↵"; color: Theme.accent; font.pixelSize: Theme.fontLg }
                    }
                    MouseArea {
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onEntered: list.currentIndex = row.index
                        onClicked: root.launch(row.modelData)
                    }
                }
            }
        }
    }
}
