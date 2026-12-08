import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/colors.mjs" as C
import "../../lib/format.mjs" as F

// The day as a horizontal strip of segments from the first to now; hover a block to read it.
ColumnLayout {
    id: root
    spacing: Theme.px(4)
    readonly property var segs: Niriban.segments
    readonly property double from: segs.length ? Date.parse(segs[0].start) : Date.now() - 3600000
    readonly property double to: Math.max(Date.now(), segs.length ? Date.parse(segs[segs.length - 1].end) : 0)
    readonly property var palette: [Theme.accent, Theme.accent2, Theme.info, Theme.good, Theme.warn, Theme.mix(Theme.accent, Theme.accent2, 0.5)]
    property var hovered: null

    function colorFor(s) { return s.meeting ? Theme.bad : palette[C.slot(s.label.replace(/ \(.*\)$/, ""), palette.length)]; }

    Item {
        Layout.fillWidth: true
        implicitHeight: Theme.px(26)
        Rectangle {
            anchors.fill: parent
            radius: Theme.radiusSm
            color: Theme.alpha(Theme.muted, 0.12)
        }
        Repeater {
            model: root.segs
            Rectangle {
                required property var modelData
                readonly property double s: Date.parse(modelData.start)
                readonly property double e: Date.parse(modelData.end)
                x: (s - root.from) / (root.to - root.from) * parent.width
                width: Math.max(1, (e - s) / (root.to - root.from) * parent.width)
                height: parent.height
                color: root.colorFor(modelData)
                opacity: root.hovered === modelData ? 1 : modelData.confidence === "low" ? 0.45 : 0.85
                radius: Math.min(Theme.px(3), width / 2)
                HoverHandler {
                    onHoveredChanged: if (hovered) root.hovered = parent.modelData; else if (root.hovered === parent.modelData) root.hovered = null
                }
            }
        }
    }
    RowLayout {
        Layout.fillWidth: true
        Txt { text: Qt.formatTime(new Date(root.from), Settings.s.clock24 ? "HH:mm" : "h:mm AP"); color: Theme.muted; font.pixelSize: Theme.fontXs }
        Txt {
            Layout.fillWidth: true
            horizontalAlignment: Text.AlignHCenter
            text: root.hovered ? `${Qt.formatTime(new Date(root.hovered.start), "HH:mm")}–${Qt.formatTime(new Date(root.hovered.end), "HH:mm")}  ${root.hovered.label}${root.hovered.task ? "  [" + root.hovered.task + "]" : ""}  ${F.dur(root.hovered.sec)}`
                                : Niriban.loadingSegments ? "Loading…" : root.segs.length ? "Hover the strip for details" : "No timeline yet"
            color: root.hovered ? Theme.text : Theme.muted
            font.pixelSize: Theme.fontXs
        }
        Txt { text: "now"; color: Theme.muted; font.pixelSize: Theme.fontXs }
    }
}
