import Quickshell.Services.Mpris
import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// Now playing: cover art, title, artist and transport controls for the most relevant player.
Card {
    id: root
    readonly property var player: Mpris.players.values.find(p => p.isPlaying) ?? Mpris.players.values[0] ?? null
    visible: player !== null

    RowLayout {
        Layout.fillWidth: true
        spacing: Theme.px(12)
        Rectangle {
            implicitWidth: Theme.px(56)
            implicitHeight: Theme.px(56)
            radius: Theme.radiusSm
            clip: true
            gradient: Gradient {
                GradientStop { position: 0; color: Theme.accent }
                GradientStop { position: 1; color: Theme.grad }
            }
            Image {
                anchors.fill: parent
                source: root.player?.trackArtUrl ?? ""
                fillMode: Image.PreserveAspectCrop
                asynchronous: true
            }
        }
        ColumnLayout {
            Layout.fillWidth: true
            spacing: 0
            Txt { Layout.fillWidth: true; text: root.player?.trackTitle || root.player?.identity || ""; font.weight: Font.DemiBold }
            Txt { Layout.fillWidth: true; text: root.player?.trackArtist ?? ""; color: Theme.subtext; font.pixelSize: Theme.fontSm }
        }
        IconButton { icon: "prev"; visible: root.player?.canGoPrevious ?? false; onClicked: root.player.previous() }
        IconButton { icon: root.player?.isPlaying ? "pause" : "play"; active: true; onClicked: root.player.togglePlaying() }
        IconButton { icon: "next"; visible: root.player?.canGoNext ?? false; onClicked: root.player.next() }
    }
}
