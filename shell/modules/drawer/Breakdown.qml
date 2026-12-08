import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/colors.mjs" as C
import "../../lib/format.mjs" as F

// Ranked totals with proportional bars (contexts or tasks).
Card {
    id: root
    property var items: []
    property int limit: 6
    property bool tasks: false
    readonly property var palette: [Theme.accent, Theme.accent2, Theme.info, Theme.good, Theme.warn, Theme.mix(Theme.accent, Theme.accent2, 0.5)]
    readonly property real maxSec: Math.max(1, ...items.map(i => i.sec))

    Repeater {
        model: root.items.slice(0, root.limit)
        ColumnLayout {
            required property var modelData
            Layout.fillWidth: true
            spacing: Theme.px(3)
            readonly property bool unassigned: root.tasks && modelData.name === "Unassigned"
            readonly property color tone: unassigned ? Theme.muted : modelData.name.startsWith("Meeting") ? Theme.bad : root.palette[C.slot(modelData.name.replace(/ \(.*\)$/, ""), root.palette.length)]
            RowLayout {
                Layout.fillWidth: true
                Txt {
                    Layout.fillWidth: true
                    text: modelData.name
                    font.pixelSize: Theme.fontSm
                    font.family: root.tasks && !unassigned ? Theme.mono : Theme.font
                    color: unassigned ? Theme.muted : Theme.text
                }
                Txt { text: F.dur(modelData.sec); font.pixelSize: Theme.fontSm; color: Theme.subtext; font.features: { "tnum": 1 } }
            }
            Rectangle {
                Layout.fillWidth: true
                implicitHeight: Theme.px(5)
                radius: height / 2
                color: Theme.alpha(Theme.muted, 0.12)
                Rectangle {
                    height: parent.height
                    radius: height / 2
                    width: parent.width * modelData.sec / root.maxSec
                    color: tone
                    Behavior on width { NumberAnimation { duration: Theme.slow; easing.type: Easing.OutCubic } }
                }
            }
        }
    }
    Txt {
        visible: root.items.length === 0
        text: "Nothing yet today"
        color: Theme.muted
        font.pixelSize: Theme.fontSm
    }
}
