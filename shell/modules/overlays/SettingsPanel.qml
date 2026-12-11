import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.services
import qs.components

// Shell preferences; every change is saved to ~/.config/niriban/shell.json at once.
Overlay {
    id: root
    open: Ui.settingsOpen
    dim: 0.45
    onDismissed: Ui.settingsOpen = false
    readonly property var s: Settings.s

    Glass {
        anchors.centerIn: parent
        width: Math.min(parent.width - Theme.px(60), Theme.px(940))
        height: Math.min(parent.height - Theme.px(80), Theme.px(720))
        color: Theme.panelStrong
        radius: Theme.radius + Theme.px(6)
        MouseArea { anchors.fill: parent }

        ColumnLayout {
            anchors.fill: parent
            anchors.margins: Theme.pad + Theme.px(4)
            spacing: Theme.px(14)

            RowLayout {
                Layout.fillWidth: true
                Icon { name: "sliders"; color: Theme.accent; size: Theme.px(22) }
                Txt { text: "Shell settings"; font.pixelSize: Theme.fontXl; font.weight: Font.Bold; Layout.fillWidth: true }
                IconButton { icon: "x"; onClicked: Ui.settingsOpen = false }
            }

            ScrollView {
                Layout.fillWidth: true
                Layout.fillHeight: true
                contentWidth: availableWidth
                clip: true
                ScrollBar.horizontal.policy: ScrollBar.AlwaysOff

                ColumnLayout {
                    width: parent.width
                    spacing: Theme.px(18)

                    SectionLabel { text: "Theme" }
                    GridLayout {
                        Layout.fillWidth: true
                        columns: 4
                        rowSpacing: Theme.px(10)
                        columnSpacing: Theme.px(10)
                        Repeater {
                            model: Theme.names
                            ThemeCard { required property string modelData; name: modelData }
                        }
                    }

                    GridLayout {
                        Layout.fillWidth: true
                        columns: 2
                        columnSpacing: Theme.px(28)
                        rowSpacing: Theme.px(18)

                        Group {
                            title: "Look"
                            Row2 { label: "Panel opacity"; Slider { Layout.preferredWidth: Theme.px(170); value: (root.s.opacity - 0.5) / 0.5; onMoved: v => root.s.opacity = 0.5 + v * 0.5 } }
                            Row2 { label: "Interface size"; Stepper { value: Math.round(root.s.uiScale * 100); step: 5; min: 80; max: 150; suffix: "%"; onChanged: v => root.s.uiScale = v / 100 } }
                            Row2 { label: "Floating bar"; Toggle { checked: root.s.barFloating; onToggled: v => root.s.barFloating = v } }
                            Row2 { label: "Bar at the bottom"; Toggle { checked: root.s.barPosition === "bottom"; onToggled: v => root.s.barPosition = v ? "bottom" : "top" } }
                            Row2 { label: "Sidebar on the left"; Toggle { checked: root.s.drawerSide === "left"; onToggled: v => root.s.drawerSide = v ? "left" : "right" } }
                            Row2 {
                                label: "Sidebar card order"
                                IconButton {
                                    icon: "refresh"
                                    label: "Reset"
                                    tip: "Cards keep the order you drag them into by their top edge"
                                    enabled: root.s.todayOrder.length > 0 || root.s.systemOrder.length > 0
                                    opacity: enabled ? 1 : 0.4
                                    onClicked: { root.s.todayOrder = []; root.s.systemOrder = []; }
                                }
                            }
                            Row2 { label: "Reduce motion"; Toggle { checked: root.s.reduceMotion; onToggled: v => root.s.reduceMotion = v } }
                            Row2 { label: "Draw wallpaper"; Toggle { checked: root.s.wallpaperEnabled; onToggled: v => root.s.wallpaperEnabled = v } }
                            TextField {
                                Layout.fillWidth: true
                                placeholderText: "Wallpaper image path (empty: theme aurora)"
                                text: root.s.wallpaper
                                color: Theme.text
                                placeholderTextColor: Theme.muted
                                font.family: Theme.font
                                background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: parent.activeFocus ? Theme.accent : Theme.line }
                                onEditingFinished: root.s.wallpaper = text.trim()
                            }
                        }

                        Group {
                            title: "Bar and clock"
                            Row2 { label: "24-hour clock"; Toggle { checked: root.s.clock24; onToggled: v => root.s.clock24 = v } }
                            Row2 { label: "Show seconds"; Toggle { checked: root.s.showSeconds; onToggled: v => root.s.showSeconds = v } }
                            Row2 {
                                label: "Date"
                                Segmented {
                                    Layout.preferredWidth: Theme.px(300)
                                    options: [{ key: "short", label: "Tue 8 Dec" }, { key: "us", label: "Tue Dec 8" }, { key: "iso", label: "ISO" }, { key: "off", label: "Off" }]
                                    current: root.s.dateFormat
                                    onPicked: k => root.s.dateFormat = k
                                }
                            }
                            Row2 {
                                label: "Week starts"
                                Segmented {
                                    Layout.preferredWidth: Theme.px(200)
                                    options: [{ key: "0", label: "Sunday" }, { key: "1", label: "Monday" }]
                                    current: String(root.s.weekStart)
                                    onPicked: k => root.s.weekStart = Number(k)
                                }
                            }
                            Row2 { label: "Window title"; Toggle { checked: root.s.showWindowTitle; onToggled: v => root.s.showWindowTitle = v } }
                            Row2 { label: "Daily goal"; Stepper { value: Reminders.goalHours; step: 0.5; min: 1; max: 14; suffix: "h"; onChanged: v => Reminders.set({ goal_hours: v }) } }
                        }

                        Group {
                            title: "Lock screen"
                            Row2 { label: "Show seconds"; Toggle { checked: root.s.lockSeconds; onToggled: v => root.s.lockSeconds = v } }
                            Row2 { label: "Show the paused item"; Toggle { checked: root.s.lockShowPaused; onToggled: v => root.s.lockShowPaused = v } }
                            Row2 { label: "Show today and goal"; Toggle { checked: root.s.lockShowDay; onToggled: v => root.s.lockShowDay = v } }
                            Row2 { label: "Show what's next"; Toggle { checked: root.s.lockShowUpcoming; onToggled: v => root.s.lockShowUpcoming = v } }
                        }

                        Group {
                            title: "Reminders"
                            Row2 { label: "Break after"; Stepper { value: Reminders.cfg.break_after_min; step: 15; max: 240; suffix: "m"; zeroText: "Off"; onChanged: v => Reminders.set({ break_after_min: v }) } }
                            Row2 { label: "Repeat break every"; Stepper { value: Reminders.cfg.break_repeat_min; step: 5; min: 5; max: 120; suffix: "m"; onChanged: v => Reminders.set({ break_repeat_min: v }) } }
                            Row2 { label: "Away counts as a break after"; Stepper { value: Reminders.cfg.away_reset_min; step: 1; max: 60; suffix: "m"; onChanged: v => Reminders.set({ away_reset_min: v }) } }
                            Row2 { label: "No task for"; Stepper { value: Reminders.cfg.no_task_after_min; step: 15; max: 240; suffix: "m"; zeroText: "Off"; onChanged: v => Reminders.set({ no_task_after_min: v }) } }
                            TimedList { Layout.fillWidth: true }
                        }

                        Group {
                            title: "Jira"
                            Txt {
                                Layout.fillWidth: true
                                visible: !Jira.enabled
                                text: "Set [jira] url, email and token_file in ~/.config/niriban/config.toml to use Jira."
                                color: Theme.muted
                                font.pixelSize: Theme.fontSm
                                wrapMode: Text.Wrap
                            }
                            Row2 {
                                label: "Project for new tickets"
                                TextField {
                                    Layout.preferredWidth: Theme.px(120)
                                    placeholderText: Jira.configProject || "OPS"
                                    text: root.s.jiraProject
                                    color: Theme.text
                                    placeholderTextColor: Theme.muted
                                    font.family: Theme.mono
                                    background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: parent.activeFocus ? Theme.accent : Theme.line }
                                    onEditingFinished: root.s.jiraProject = text.trim().toUpperCase()
                                }
                            }
                            Row2 { label: "Tickets listed"; Stepper { value: root.s.jiraRows; step: 1; min: 3; max: 10; onChanged: v => root.s.jiraRows = v } }
                        }

                        Group {
                            title: "Session and displays"
                            Row2 { label: "Lock when idle"; Stepper { value: root.s.lockAfterMin; step: 1; max: 120; suffix: "m"; zeroText: "Never"; onChanged: v => root.s.lockAfterMin = v } }
                            Row2 { label: "Suspend when idle"; Stepper { value: root.s.suspendAfterMin; step: 5; max: 240; suffix: "m"; zeroText: "Never"; onChanged: v => root.s.suspendAfterMin = v } }
                            Row2 { label: "Lock before suspend"; Toggle { checked: root.s.lockBeforeSuspend; onToggled: v => root.s.lockBeforeSuspend = v } }
                            Row2 { visible: Wm.kind === "niri"; label: "Put windows back on dock"; Toggle { checked: root.s.restoreWindows; onToggled: v => root.s.restoreWindows = v } }
                            Row2 { visible: Wm.kind === "niri"; label: "Restore monitor layout"; Toggle { checked: root.s.restoreOutputs; onToggled: v => root.s.restoreOutputs = v } }
                            Row2 { label: "Be the notification daemon"; Toggle { checked: root.s.notificationServer; onToggled: v => root.s.notificationServer = v } }
                            Row2 { label: "Be the polkit agent"; Toggle { checked: root.s.polkitAgent; onToggled: v => root.s.polkitAgent = v } }
                            Row2 {
                                visible: Wm.kind === "niri"
                                label: Placement.known + " monitor setup" + (Placement.known === 1 ? "" : "s") + " remembered"
                                IconButton { icon: "trash"; label: "Forget"; onClicked: Placement.forget() }
                            }
                        }
                    }
                }
            }
        }
    }

    component Group: ColumnLayout {
        property string title
        Layout.fillWidth: true
        Layout.alignment: Qt.AlignTop
        spacing: Theme.px(10)
        SectionLabel { text: title }
    }

    component Row2: RowLayout {
        property string label
        Layout.fillWidth: true
        Txt { text: label; Layout.fillWidth: true; font.pixelSize: Theme.fontSm }
    }

    component ThemeCard: Rectangle {
        id: card
        property string name
        readonly property var p: Theme.palette(name)
        readonly property bool chosen: Settings.s.theme === name
        Layout.fillWidth: true
        implicitHeight: Theme.px(96)
        radius: Theme.radius
        color: p.base
        border.width: chosen ? 2 : 1
        border.color: chosen ? Theme.accent : Theme.line
        scale: cm.containsMouse ? 1.03 : 1
        Behavior on scale { NumberAnimation { duration: Theme.fast } }
        Rectangle {
            anchors.fill: parent
            anchors.margins: 1
            radius: parent.radius
            gradient: Gradient {
                GradientStop { position: 0; color: Qt.rgba(0, 0, 0, 0) }
                GradientStop { position: 1; color: Theme.alpha(Qt.lighter(card.p.accent, 1.0), 0.22) }
            }
        }
        Column {
            anchors.left: parent.left
            anchors.bottom: parent.bottom
            anchors.margins: Theme.px(12)
            spacing: Theme.px(6)
            Row {
                spacing: Theme.px(4)
                Repeater {
                    model: [card.p.accent, card.p.accent2, card.p.good, card.p.warn, card.p.bad]
                    Rectangle { required property string modelData; width: Theme.px(14); height: width; radius: width / 2; color: modelData }
                }
            }
            Text { text: card.name; color: card.p.text; font.family: Theme.font; font.pixelSize: Theme.fontMd; font.weight: Font.Bold }
        }
        Icon { visible: card.chosen; name: "check"; color: card.p.accent; anchors.right: parent.right; anchors.top: parent.top; anchors.margins: Theme.px(10) }
        MouseArea { id: cm; anchors.fill: parent; hoverEnabled: true; cursorShape: Qt.PointingHandCursor; onClicked: Settings.s.theme = card.name }
    }

    component TimedList: ColumnLayout {
        spacing: Theme.px(6)
        Repeater {
            model: Reminders.cfg.timed
            RowLayout {
                required property var modelData
                required property int index
                Layout.fillWidth: true
                Chip { text: modelData.at; icon: "clock"; tone: Theme.accent2; mono: true }
                Txt { text: modelData.text; Layout.fillWidth: true; font.pixelSize: Theme.fontSm }
                Txt { text: (modelData.days ?? []).length === 5 ? "Weekdays" : (modelData.days ? "Some days" : "Daily"); color: Theme.muted; font.pixelSize: Theme.fontXs }
                IconButton {
                    icon: "trash"; iconSize: Theme.px(14); implicitHeight: Theme.px(24)
                    onClicked: { const l = Reminders.cfg.timed.slice(); l.splice(index, 1); Reminders.set({ timed: l }); }
                }
            }
        }
        RowLayout {
            Layout.fillWidth: true
            TextField {
                id: at
                Layout.preferredWidth: Theme.px(72)
                placeholderText: "09:45"
                inputMask: "99:99"
                color: Theme.text
                font.family: Theme.mono
                background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: parent.activeFocus ? Theme.accent : Theme.line }
            }
            TextField {
                id: what
                Layout.fillWidth: true
                placeholderText: "Remind me to…"
                placeholderTextColor: Theme.muted
                color: Theme.text
                font.family: Theme.font
                background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: parent.activeFocus ? Theme.accent : Theme.line }
                onAccepted: add.clicked(null)
            }
            IconButton {
                id: add
                icon: "plus"
                active: true
                onClicked: {
                    if (!/^\d\d:\d\d$/.test(at.text) || !what.text.trim()) return;
                    Reminders.set({ timed: Reminders.cfg.timed.concat([{ at: at.text, text: what.text.trim(), days: [1, 2, 3, 4, 5] }]) });
                    what.text = "";
                }
            }
        }
    }
}
