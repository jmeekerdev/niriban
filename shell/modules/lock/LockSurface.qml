import Quickshell
import Quickshell.Services.UPower
import QtQuick
import QtQuick.Layouts
import QtQuick.Effects
import qs.services
import qs.components
import "../../lib/format.mjs" as F
import "../../lib/lock.mjs" as L

// What a lock surface shows: a large clock, the password pill, a niriban day summary and power actions.
Item {
    id: root
    property var lock
    property var screen
    readonly property bool main: Ui.isFocused(screen)

    // Backdrop: blurred wallpaper image if set, else the theme aurora.
    Image {
        id: wall
        anchors.fill: parent
        source: Settings.s.wallpaper ? "file://" + Settings.s.wallpaper : ""
        fillMode: Image.PreserveAspectCrop
        visible: false
        asynchronous: true
    }
    MultiEffect {
        anchors.fill: parent
        source: wall
        visible: wall.status === Image.Ready
        blurEnabled: true
        blur: 1.0
        blurMax: 64
        brightness: Theme.dark ? -0.25 : 0
    }
    Rectangle {
        anchors.fill: parent
        visible: wall.status !== Image.Ready
        gradient: Gradient {
            GradientStop { position: 0; color: Theme.mix(Theme.bg, Theme.accent, 0.22) }
            GradientStop { position: 0.55; color: Theme.bg }
            GradientStop { position: 1; color: Theme.mix(Theme.bg, Theme.accent2, 0.18) }
        }
    }

    SystemClock { id: clock; precision: SystemClock.Seconds }

    ColumnLayout {
        anchors.horizontalCenter: parent.horizontalCenter
        y: parent.height * 0.2
        spacing: Theme.px(6)

        RowLayout {
            Layout.alignment: Qt.AlignHCenter
            readonly property var clk: L.clockPattern(Settings.s)
            readonly property var parts: L.splitClock(Qt.formatTime(clock.date, clk.pattern), clk.split)
            spacing: Theme.px(10)
            Txt {
                text: parent.parts.time
                font.pixelSize: Theme.px(120)
                font.weight: Font.Light
                font.features: { "tnum": 1 }
            }
            Txt {
                visible: parent.parts.suffix !== ""
                Layout.alignment: Qt.AlignBaseline
                text: parent.parts.suffix
                font.pixelSize: Theme.px(36)
                font.weight: Font.Light
                color: Theme.subtext
            }
        }
        Txt {
            Layout.alignment: Qt.AlignHCenter
            text: Qt.formatDate(clock.date, L.lockDate(Settings.s.dateFormat))
            font.pixelSize: Theme.fontXl
            color: Theme.subtext
        }
    }

    ColumnLayout {
        anchors.centerIn: parent
        anchors.verticalCenterOffset: parent.height * 0.12
        spacing: Theme.px(14)
        visible: root.main

        Rectangle {
            Layout.alignment: Qt.AlignHCenter
            implicitWidth: Theme.px(84)
            implicitHeight: Theme.px(84)
            radius: width / 2
            gradient: Gradient {
                GradientStop { position: 0; color: Theme.accent }
                GradientStop { position: 1; color: Theme.grad }
            }
            Txt {
                anchors.centerIn: parent
                text: (Quickshell.env("USER") ?? "?").slice(0, 1).toUpperCase()
                font.pixelSize: Theme.px(38)
                font.weight: Font.Bold
                color: Theme.onAccent
            }
        }
        Txt {
            Layout.alignment: Qt.AlignHCenter
            text: Quickshell.env("USER") ?? ""
            font.pixelSize: Theme.fontLg
            font.weight: Font.DemiBold
        }

        Rectangle {
            id: field
            Layout.alignment: Qt.AlignHCenter
            implicitWidth: Theme.px(340)
            implicitHeight: Theme.px(52)
            radius: height / 2
            color: Theme.alpha(Theme.base, 0.75)
            border.width: 1.5
            border.color: root.lock.error ? Theme.bad : input.activeFocus ? Theme.accent : Theme.line
            property real shake: 0
            transform: Translate { x: field.shake }
            SequentialAnimation {
                id: shakeAnim
                NumberAnimation { target: field; property: "shake"; to: -14; duration: 50 }
                NumberAnimation { target: field; property: "shake"; to: 12; duration: 70 }
                NumberAnimation { target: field; property: "shake"; to: -8; duration: 70 }
                NumberAnimation { target: field; property: "shake"; to: 0; duration: 60 }
            }
            Connections { target: root.lock; function onFailed() { shakeAnim.restart(); } }

            Row {
                anchors.centerIn: parent
                spacing: Theme.px(8)
                visible: root.lock.password.length > 0
                Repeater {
                    model: Math.min(root.lock.password.length, 24)
                    Rectangle { width: Theme.px(9); height: width; radius: width / 2; color: Theme.text }
                }
            }
            Txt {
                anchors.centerIn: parent
                visible: root.lock.password.length === 0
                text: root.lock.busy ? "Checking…" : "Password"
                color: Theme.muted
            }
            Icon {
                anchors.right: parent.right
                anchors.rightMargin: Theme.px(16)
                anchors.verticalCenter: parent.verticalCenter
                name: root.lock.busy ? "clock" : "lock"
                color: Theme.accent
            }
            // Invisible input: keeps the typed text out of any widget that could render it.
            TextInput {
                id: input
                anchors.fill: parent
                opacity: 0
                focus: root.main
                echoMode: TextInput.Password
                text: root.lock.password
                onTextChanged: { root.lock.password = text; if (text) root.lock.error = ""; }
                onAccepted: root.lock.submit()
                Keys.onEscapePressed: root.lock.password = ""
            }
        }
        Txt {
            Layout.alignment: Qt.AlignHCenter
            text: root.lock.error
            visible: text !== ""
            color: Theme.bad
            font.pixelSize: Theme.fontSm
        }
        Txt {
            Layout.alignment: Qt.AlignHCenter
            visible: Niri.state.keyboard !== ""
            text: Niri.state.keyboard
            color: Theme.muted
            font.pixelSize: Theme.fontXs
        }
    }

    // Bottom left: niriban widgets (paused item, today and goal, what's next), each switchable in Settings.
    LockWidgets {
        anchors.bottom: parent.bottom
        anchors.left: parent.left
        anchors.margins: Theme.px(28)
        anchors.bottomMargin: Theme.px(28) + Theme.px(44) + Theme.px(12)
        width: Math.min(Theme.px(520), parent.width * 0.4)
        visible: root.main
        paused: root.lock.paused
    }

    // Bottom bar: day summary, battery and power actions.
    RowLayout {
        anchors.bottom: parent.bottom
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.margins: Theme.px(28)
        visible: root.main
        spacing: Theme.px(10)

        Glass {
            id: day
            visible: Niriban.connected && Settings.s.lockShowDay
            implicitWidth: summary.implicitWidth + Theme.px(28)
            implicitHeight: Theme.px(44)
            radius: height / 2
            readonly property var g: L.goal(Niriban.trackedSec, Reminders.goalHours)
            RowLayout {
                id: summary
                anchors.centerIn: parent
                spacing: Theme.px(10)
                Ring { implicitWidth: Theme.px(22); implicitHeight: implicitWidth; thickness: Theme.px(4); value: day.g.value }
                Txt { text: "Today " + F.dur(Niriban.trackedSec); font.weight: Font.DemiBold; font.pixelSize: Theme.fontSm }
                Txt {
                    text: day.g.left > 0 ? "· " + F.dur(day.g.left) + " to goal" : "· goal met"
                    color: Theme.subtext
                    font.pixelSize: Theme.fontSm
                }
                Txt { text: Niriban.today.contexts.length ? "· mostly " + Niriban.today.contexts[0].name : ""; color: Theme.subtext; font.pixelSize: Theme.fontSm }
            }
        }
        Item { Layout.fillWidth: true }
        Glass {
            id: batt
            readonly property var dev: UPower.displayDevice
            visible: dev && dev.isLaptopBattery && dev.isPresent
            implicitWidth: Theme.px(84)
            implicitHeight: Theme.px(44)
            radius: height / 2
            Txt {
                anchors.centerIn: parent
                text: batt.visible ? Math.round(batt.dev.percentage > 1 ? batt.dev.percentage : batt.dev.percentage * 100) + "%" : ""
                font.pixelSize: Theme.fontSm
            }
        }
        // Reboot and power off need a second press within 3 s; a stray click on a locked screen shouldn't end the session.
        Timer { id: disarm; interval: 3000; onTriggered: actions.armed = "" }
        Repeater {
            id: actions
            property string armed: ""
            model: [
                { icon: "moon", confirm: false, cmd: ["systemctl", "suspend"] },
                { icon: "reboot", confirm: true, cmd: ["systemctl", "reboot"] },
                { icon: "power", confirm: true, cmd: ["systemctl", "poweroff"] },
            ]
            Glass {
                id: action
                required property var modelData
                readonly property bool armed: actions.armed === modelData.icon
                implicitWidth: Math.max(Theme.px(44), btn.implicitWidth + Theme.px(8))
                implicitHeight: Theme.px(44)
                radius: height / 2
                IconButton {
                    id: btn
                    anchors.centerIn: parent
                    icon: action.modelData.icon
                    label: action.armed ? "Press again" : ""
                    active: action.armed
                    onClicked: {
                        if (action.modelData.confirm && !action.armed) {
                            actions.armed = action.modelData.icon;
                            disarm.restart();
                            return;
                        }
                        actions.armed = "";
                        Quickshell.execDetached(action.modelData.cmd);
                    }
                }
            }
        }
    }
}
