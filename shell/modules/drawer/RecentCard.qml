import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components
import "../../lib/format.mjs" as F

// The latest stretches of work, newest first, skipping sub-minute blips; click one to relabel or drop it.
Card {
    id: root
    title: "Recent"
    readonly property var rows: Niriban.segments.filter(s => s.sec >= 60).slice(-7).reverse()
    property string editing: ""   // start time of the segment being edited

    Repeater {
        model: root.rows
        ColumnLayout {
            id: entry
            required property var modelData
            readonly property bool open: root.editing === modelData.start
            Layout.fillWidth: true
            spacing: Theme.px(6)

            Rectangle {
                Layout.fillWidth: true
                implicitHeight: row.implicitHeight + Theme.px(6)
                radius: Theme.radiusSm
                color: entry.open || hover.containsMouse ? Theme.hover : "transparent"
                RowLayout {
                    id: row
                    anchors.fill: parent
                    anchors.leftMargin: Theme.px(4)
                    anchors.rightMargin: Theme.px(4)
                    spacing: Theme.px(10)
                    Txt {
                        text: Qt.formatTime(new Date(entry.modelData.start), Settings.s.clock24 ? "HH:mm" : "h:mm")
                        color: Theme.muted
                        font.family: Theme.mono
                        font.pixelSize: Theme.fontXs
                    }
                    Rectangle {
                        implicitWidth: Theme.px(3)
                        implicitHeight: Theme.px(18)
                        radius: 2
                        color: entry.modelData.meeting ? Theme.bad : entry.modelData.confidence === "low" ? Theme.info : Theme.accent
                    }
                    Txt {
                        Layout.fillWidth: true
                        text: entry.modelData.label + (entry.modelData.confidence === "low" ? " ?" : "")
                        font.pixelSize: Theme.fontSm
                        elide: Text.ElideRight
                    }
                    Chip { visible: !!entry.modelData.task; text: entry.modelData.task ?? ""; tone: Theme.accent2; mono: true; implicitHeight: Theme.px(20) }
                    Txt { text: F.dur(entry.modelData.sec); color: Theme.subtext; font.pixelSize: Theme.fontSm }
                }
                MouseArea {
                    id: hover
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.editing = entry.open ? "" : entry.modelData.start
                }
            }
            Loader {
                Layout.fillWidth: true
                Layout.bottomMargin: Theme.px(6)
                active: entry.open
                visible: active
                sourceComponent: TrackForm { segment: entry.modelData; onDone: root.editing = "" }
            }
        }
    }
    Txt {
        visible: root.rows.length === 0
        text: Niriban.loadingSegments ? "Loading…" : "Nothing recorded yet"
        color: Theme.muted
        font.pixelSize: Theme.fontSm
    }
}
