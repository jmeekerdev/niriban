pragma Singleton
import Quickshell
import QtQuick

// Which overlay is open, and on which screen; overlays follow the focused monitor.
Singleton {
    id: root

    property bool drawerOpen: false
    property var drawerScreen: null       // the drawer stays on the monitor it opened on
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

    // Focus moving to another monitor closes the drawer rather than moving it there.
    onFocusedScreenChanged: if (drawerOpen && focusedScreen !== drawerScreen) drawerOpen = false

    // Compared by identity: reading a property of a monitor that is gone is how docking crashed the shell.
    function isFocused(screen) { return !!screen && focusedScreen === screen; }

    // Monitors that get per-screen windows: a removed one leaves at once, new ones join when outputs settle,
    // so docking builds bars once instead of for every intermediate monitor layout.
    property var screens: Quickshell.screens.slice()
    readonly property var liveScreens: Quickshell.screens
    onLiveScreensChanged: {
        screens = screens.filter(s => liveScreens.includes(s));
        settle.restart();
    }
    Timer {
        id: settle
        interval: 750
        onTriggered: root.screens = root.liveScreens.slice()
    }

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
        drawerScreen = focusedScreen;
        drawerOpen = true;
    }
}
