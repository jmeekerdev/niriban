import Quickshell
import Quickshell.Wayland
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.services
import qs.components
import qs.modules.notifications
import "../../lib/colors.mjs" as C
import "../../lib/pointer.mjs" as P

// Slide-out sidebar on the focused monitor: Today (niriban) and System (quick settings, media, notifications).
PanelWindow {
    id: root
    required property var modelData
    screen: modelData
    readonly property bool shown: Ui.drawerOpen && Ui.drawerScreen === modelData
    readonly property bool onLeft: Settings.s.drawerSide === "left"
    visible: shown || slideAnim.running

    anchors { top: true; bottom: true; left: true; right: true }
    exclusionMode: ExclusionMode.Ignore
    WlrLayershell.layer: WlrLayer.Top
    WlrLayershell.namespace: "niriban-drawer"
    WlrLayershell.keyboardFocus: shown ? WlrKeyboardFocus.OnDemand : WlrKeyboardFocus.None
    color: "transparent"

    onShownChanged: if (shown) {
        Niriban.loadSegments();
        Worklog.reload();
    }

    // Scrim: dims the desktop a touch and closes the drawer when clicked.
    Rectangle {
        anchors.fill: parent
        color: Theme.alpha("#000000", Theme.dark ? 0.28 : 0.14)
        opacity: root.shown ? 1 : 0
        Behavior on opacity { NumberAnimation { duration: Theme.normal } }
        MouseArea { anchors.fill: parent; onClicked: Ui.drawerOpen = false }
    }

    // The pointer crossing to another monitor closes the drawer.
    Item {
        anchors.fill: parent
        z: 10   // above the panel, which would otherwise take the hover; a handler alone blocks nothing
        HoverHandler {
            property point last
            onPointChanged: if (hovered) last = point.position
            onHoveredChanged: if (!hovered && root.shown && P.leftScreen(last, root.width, root.height, Settings.s.barPosition))
                Ui.drawerOpen = false
        }
    }

    Glass {
        id: panel
        width: Theme.px(440)
        anchors.top: parent.top
        anchors.bottom: parent.bottom
        anchors.margins: Theme.px(10)
        anchors.topMargin: Settings.s.barPosition === "top" ? Theme.barHeight + Theme.barMargin + Theme.px(8) : Theme.px(10)
        anchors.bottomMargin: Settings.s.barPosition === "bottom" ? Theme.barHeight + Theme.barMargin + Theme.px(8) : Theme.px(10)
        color: Theme.panelStrong
        radius: Theme.radius + Theme.px(4)
        property real offset: root.shown ? 0 : width + Theme.px(30)
        x: root.onLeft ? Theme.px(10) - offset : parent.width - width - Theme.px(10) + offset
        Behavior on offset { NumberAnimation { id: slideAnim; duration: Theme.slow; easing.type: Easing.OutCubic } }

        MouseArea { anchors.fill: parent }   // swallow clicks so they don't reach the scrim
        Keys.onEscapePressed: Ui.drawerOpen = false
        focus: root.shown

        ColumnLayout {
            anchors.fill: parent
            anchors.margins: Theme.pad
            spacing: Theme.px(12)

            // Header: greeting, date and tabs.
            RowLayout {
                Layout.fillWidth: true
                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 0
                    Txt { text: C.greeting(new Date().getHours()); font.pixelSize: Theme.fontXl; font.weight: Font.Bold }
                    Txt { text: Qt.formatDate(new Date(), "dddd, d MMMM"); color: Theme.subtext; font.pixelSize: Theme.fontSm }
                }
                Item { Layout.fillWidth: true }
                IconButton { icon: "sliders"; onClicked: { Ui.drawerOpen = false; Ui.settingsOpen = true; } }
                IconButton { icon: "x"; onClicked: Ui.drawerOpen = false }
            }
            Segmented {
                Layout.fillWidth: true
                options: [{ key: "today", label: "Today", icon: "target" }, { key: "system", label: "System", icon: "sliders" }]
                current: Ui.drawerTab
                onPicked: k => Ui.drawerTab = k
            }

            ScrollView {
                Layout.fillWidth: true
                Layout.fillHeight: true
                visible: Ui.drawerTab === "today"
                contentWidth: availableWidth
                clip: true
                ScrollBar.horizontal.policy: ScrollBar.AlwaysOff

                ColumnLayout {
                    width: parent.width
                    spacing: Theme.px(12)
                    DayCard {}
                    NowCard {}
                    JiraCard {}
                    Breakdown { title: "Where the time went"; items: Niriban.today.contexts }
                    Breakdown { title: "Tasks"; items: Niriban.today.tasks; tasks: true }
                    WorklogCard {}
                    UpcomingCard {}
                    RecentCard {}
                    Breakdown { title: "By user"; items: Niriban.today.users ?? []; visible: items.length > 0 }
                }
            }
            ScrollView {
                Layout.fillWidth: true
                Layout.fillHeight: true
                visible: Ui.drawerTab === "system"
                contentWidth: availableWidth
                clip: true
                ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
                SystemTab { width: parent.width }
            }
        }
    }
}
