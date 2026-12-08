import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// Accent orb that opens the launcher; right-click opens settings.
Rectangle {
    Layout.alignment: Qt.AlignVCenter
    implicitWidth: Theme.px(30)
    implicitHeight: Theme.px(30)
    radius: width / 2
    gradient: Gradient {
        orientation: Gradient.Horizontal
        GradientStop { position: 0; color: Theme.accent }
        GradientStop { position: 1; color: Theme.grad }
    }
    scale: ma.pressed ? 0.92 : ma.containsMouse ? 1.06 : 1
    Behavior on scale { NumberAnimation { duration: Theme.fast; easing.type: Easing.OutBack } }

    Icon {
        anchors.centerIn: parent
        name: "sparkle"
        size: Theme.px(17)
        color: Theme.onAccent
        rotation: ma.containsMouse ? 45 : 0
        Behavior on rotation { NumberAnimation { duration: Theme.slow; easing.type: Easing.OutCubic } }
    }
    MouseArea {
        id: ma
        anchors.fill: parent
        hoverEnabled: true
        acceptedButtons: Qt.LeftButton | Qt.RightButton
        cursorShape: Qt.PointingHandCursor
        onClicked: m => {
            if (m.button === Qt.RightButton) Ui.settingsOpen = true;
            else Ui.launcherOpen = !Ui.launcherOpen;
        }
    }
}
