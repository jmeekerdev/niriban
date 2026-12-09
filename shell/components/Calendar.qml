import QtQuick
import QtQuick.Layouts
import qs.services
import "../lib/calendar.mjs" as Cal

// Month grid starting on the configured weekday, with month navigation and today highlighted.
ColumnLayout {
    id: root
    property date today: new Date()
    property int offset: 0
    readonly property date month: new Date(today.getFullYear(), today.getMonth() + offset, 1)
    readonly property int lead: Cal.lead(month, Settings.s.weekStart)
    spacing: Theme.px(8)

    RowLayout {
        Layout.fillWidth: true
        Txt {
            Layout.fillWidth: true
            text: Qt.formatDate(root.month, "MMMM yyyy")
            font.pixelSize: Theme.fontLg
            font.weight: Font.Bold
        }
        IconButton { icon: "chev-l"; onClicked: root.offset-- }
        IconButton { icon: "calendar"; visible: root.offset !== 0; onClicked: root.offset = 0 }
        IconButton { icon: "chev-r"; onClicked: root.offset++ }
    }

    GridLayout {
        Layout.fillWidth: true
        columns: 7
        rowSpacing: Theme.px(2)
        columnSpacing: Theme.px(2)
        Repeater {
            model: Cal.weekdays(Settings.s.weekStart)
            Txt {
                required property string modelData
                Layout.fillWidth: true
                Layout.preferredWidth: 1   // equal columns regardless of text width
                horizontalAlignment: Text.AlignHCenter
                text: modelData
                color: Theme.muted
                font.pixelSize: Theme.fontXs
                font.weight: Font.Bold
            }
        }
        Repeater {
            model: 42
            Rectangle {
                required property int index
                readonly property date day: new Date(root.month.getFullYear(), root.month.getMonth(), index - root.lead + 1)
                readonly property bool inMonth: day.getMonth() === root.month.getMonth()
                readonly property bool isToday: day.toDateString() === root.today.toDateString()
                Layout.fillWidth: true
                Layout.preferredWidth: 1
                implicitHeight: Theme.px(34)
                radius: Theme.radiusSm
                color: isToday ? Theme.accent : "transparent"
                Txt {
                    anchors.centerIn: parent
                    text: parent.day.getDate()
                    color: parent.isToday ? Theme.onAccent : parent.inMonth ? Theme.text : Theme.alpha(Theme.muted, 0.6)
                    font.weight: parent.isToday ? Font.Bold : Font.Normal
                    font.pixelSize: Theme.fontSm
                }
            }
        }
    }
}
