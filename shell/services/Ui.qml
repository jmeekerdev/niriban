pragma Singleton
import Quickshell
import QtQuick

// Which overlay is open, and on which screen; overlays follow the focused monitor.
Singleton {
    id: root

    property bool drawerOpen: false
    property string drawerTab: "today"   // today | system
    property bool launcherOpen: false
    property bool powerOpen: false
    property bool settingsOpen: false
    property string popup: ""            // name of the open bar popup, e.g. "network"
    property string popupScreen: ""

    readonly property var focusedScreen: {
        const name = Niri.focusedOutput;
        return Quickshell.screens.find(s => s.name === name) ?? Quickshell.screens[0] ?? null;
    }

    function isFocused(screen) { return focusedScreen && screen && focusedScreen.name === screen.name; }

    function togglePopup(name, screen) {
        if (popup === name && popupScreen === screen.name) {
            popup = "";
        } else {
            popup = name;
            popupScreen = screen.name;
        }
    }

    function closeAll() {
        popup = "";
        launcherOpen = false;
        powerOpen = false;
        settingsOpen = false;
    }

    function toggleDrawer(tab) {
        if (drawerOpen && (!tab || tab === drawerTab)) {
            drawerOpen = false;
            return;
        }
        if (tab) drawerTab = tab;
        popup = "";
        drawerOpen = true;
    }
}
