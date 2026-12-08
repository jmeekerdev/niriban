import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/format.mjs" as F

// The latest stretches of work, newest first, skipping sub-minute blips.
Card {
    id: root
    title: "Recent"
    readonly property var rows: Niriban.segments.filter(s => s.sec >= 60).slice(-7).reverse()

    Repeater {
        model: root.rows
        RowLayout {
            required property var modelData
            Layout.fillWidth: true
            spacing: Theme.px(10)
            Txt {
                text: Qt.formatTime(new Date(modelData.start), Settings.s.clock24 ? "HH:mm" : "h:mm")
                color: Theme.muted
                font.family: Theme.mono
                font.pixelSize: Theme.fontXs
            }
            Rectangle {
                implicitWidth: Theme.px(3)
                implicitHeight: Theme.px(18)
                radius: 2
                color: modelData.meeting ? Theme.bad : modelData.confidence === "low" ? Theme.info : Theme.accent
            }
            Txt {
                Layout.fillWidth: true
                text: modelData.label + (modelData.confidence === "low" ? " ?" : "")
                font.pixelSize: Theme.fontSm
            }
            Chip { visible: !!modelData.task; text: modelData.task ?? ""; tone: Theme.accent2; mono: true; implicitHeight: Theme.px(20) }
            Txt { text: F.dur(modelData.sec); color: Theme.subtext; font.pixelSize: Theme.fontSm }
        }
    }
    Txt {
        visible: root.rows.length === 0
        text: Niriban.loadingSegments ? "Loading…" : "Nothing recorded yet"
        color: Theme.muted
        font.pixelSize: Theme.fontSm
    }
}
