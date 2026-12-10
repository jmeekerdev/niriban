import Quickshell
import Quickshell.Wayland
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// One bar per monitor: floating glass islands (or one attached strip) with workspaces, niriban status and system tray.
PanelWindow {
    id: bar
    required property var modelData
    screen: modelData
    // Read once: before a removed monitor's bar goes away, Qt moves it to another screen.
    property string output: ""
    Component.onCompleted: output = modelData.name

    readonly property bool top: Settings.s.barPosition !== "bottom"
    readonly property bool floating: Settings.s.barFloating
    readonly property int m: Theme.barMargin

    anchors {
        top: bar.top
        bottom: !bar.top
        left: true
        right: true
    }
    implicitHeight: Theme.barHeight + m + (floating ? Theme.px(6) : 0)
    exclusiveZone: Theme.barHeight + m
    color: "transparent"
    WlrLayershell.namespace: "niriban-bar"
    WlrLayershell.layer: WlrLayer.Top

    IdleInhibitor {
        window: bar
        enabled: Session.caffeine
    }

    // Attached style: one strip across the whole edge.
    Glass {
        visible: !bar.floating
        anchors.fill: islands
        radius: 0
        shadow: false
        color: Theme.panelStrong
    }

    Item {
        id: islands
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.leftMargin: bar.m
        anchors.rightMargin: bar.m
        y: bar.top ? bar.m : parent.height - height - bar.m
        height: Theme.barHeight

        Island {
            id: left
            anchors.left: parent.left
            content: RowLayout {
                spacing: Theme.px(4)
                LauncherButton {}
                Workspaces { output: bar.output }
                WindowTitle {
                    output: bar.output
                    visible: Settings.s.showWindowTitle
                    Layout.maximumWidth: Math.max(0, center.x - left.x - Theme.px(260))
                }
            }
        }

        Island {
            id: center
            anchors.horizontalCenter: parent.horizontalCenter
            content: NiribanPill { screen: bar.modelData }
        }

        Island {
            id: right
            anchors.right: parent.right
            content: RowLayout {
                spacing: Theme.px(2)
                Tray { barWindow: bar }
                NetworkButton { screen: bar.modelData }
                AudioButton { screen: bar.modelData }
                BatteryButton {}
                NotifButton {}
                ClockButton { screen: bar.modelData }
                IconButton {
                    icon: "power"
                    iconColor: Theme.bad
                    onClicked: Ui.powerOpen = true
                }
            }
        }
    }

    component Island: Item {
        id: island
        property alias content: holder.data
        height: Theme.barHeight
        width: holder.childrenRect.width + Theme.px(12)
        Glass {
            anchors.fill: parent
            visible: bar.floating
            radius: height / 2
        }
        Item {
            id: holder
            anchors.verticalCenter: parent.verticalCenter
            x: Theme.px(6)
            height: parent.height - Theme.px(8)
            width: childrenRect.width
        }
    }
}
