//@ pragma UseQApplication
import Quickshell
import Quickshell.Io
import QtQuick
import qs.services
import qs.modules.bar
import qs.modules.wallpaper
import qs.modules.drawer
import qs.modules.notifications
import qs.modules.overlays
import qs.modules.lock
import qs.modules.polkit

// niriban shell: a Quickshell desktop shell for niri, sway and Hyprland built around niriban's live work tracking.
ShellRoot {
    Variants {
        model: Ui.screens
        Scope {
            id: perScreen
            required property var modelData
            Wallpaper { modelData: perScreen.modelData }
            Bar { modelData: perScreen.modelData }
            Drawer { modelData: perScreen.modelData }
            Popups { modelData: perScreen.modelData }
            Nudges { modelData: perScreen.modelData }
            Osd { modelData: perScreen.modelData }
            Launcher { modelData: perScreen.modelData }
            PowerMenu { modelData: perScreen.modelData }
            SettingsPanel { modelData: perScreen.modelData }
        }
    }

    Lock {}

    LazyLoader {
        active: Settings.ready && Settings.s.polkitAgent
        PolkitDialog {}
    }

    // Singletons start lazily; these run in the background from the start.
    Component.onCompleted: [Reminders.seen, Placement.known, Session.locked, Notifs.unread]

    // `qs -c niriban ipc call shell <function>`; bind these to keys in niri's config.
    IpcHandler {
        target: "shell"
        function today(): void { Ui.toggleDrawer("today"); }
        function system(): void { Ui.toggleDrawer("system"); }
        function drawer(): void { Ui.toggleDrawer(""); }
        function track(): void { if (!Ui.drawerOpen || Ui.drawerTab !== "today") Ui.toggleDrawer("today"); Niriban.trackOpen = true; }
        function trackStop(): void { Niriban.track(["stop"]); }
        function jiraOpen(key: string): void { Jira.open(key.trim().toUpperCase()); }
        function worklog(): void { if (!Ui.drawerOpen || Ui.drawerTab !== "today") Ui.toggleDrawer("today"); Worklog.load(); }
        // Dev only (NIRIBAN_SHELL_NOGRAB=1): open a bar popup without a click.
        function popup(name: string): void { if (Ui.focusedScreen) Ui.togglePopup(name, Ui.focusedScreen); }
        function launcher(): void { Ui.launcherOpen = !Ui.launcherOpen; }
        function power(): void { Ui.powerOpen = !Ui.powerOpen; }
        function settings(): void { Ui.settingsOpen = !Ui.settingsOpen; }
        function lock(): void { Session.lock(); }
        function lockState(): string { return Session.lockState; }
        function reload(): void { Session.restartShell(); }
        function volumeUp(): void { Audio.nudge(0.05); }
        function volumeDown(): void { Audio.nudge(-0.05); }
        function mute(): void { Audio.toggleMute(); }
        function micMute(): void { Audio.toggleMic(); }
        function brightnessUp(): void { Brightness.nudge(0.05); }
        function brightnessDown(): void { Brightness.nudge(-0.05); }
        function dnd(): void { Settings.s.dnd = !Settings.s.dnd; }
        function theme(name: string): void { if (Theme.names.includes(name)) Settings.s.theme = name; }
        function notify(summary: string, body: string): void { Notifs.notify(summary, body); }
        function closeAll(): void { Ui.closeAll(); Ui.drawerOpen = false; }
    }
}
