import Quickshell
import Quickshell.Widgets
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// The active window of this monitor's active workspace: app icon and title.
RowLayout {
    id: root
    property string output
    spacing: Theme.px(7)
    Layout.leftMargin: Theme.px(6)
    Layout.rightMargin: Theme.px(8)

    readonly property var ws: Niri.workspacesOn(output).find(w => w.is_active) ?? null
    readonly property var win: ws && ws.active_window_id !== null ? Niri.state.windows[ws.active_window_id] ?? null : null
    readonly property var entry: win ? DesktopEntries.heuristicLookup(win.app_id) : null
    visible: win !== null

    IconImage {
        Layout.alignment: Qt.AlignVCenter
        implicitSize: Theme.px(18)
        source: root.entry ? Quickshell.iconPath(root.entry.icon, true) : ""
        visible: source != ""
    }
    Txt {
        Layout.fillWidth: true
        Layout.maximumWidth: Theme.px(420)
        text: root.win ? root.win.title : ""
        color: Niri.focusedOutput === root.output ? Theme.text : Theme.subtext
        font.pixelSize: Theme.fontSm
    }
}
