import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// Today's remaining timed reminders; hidden when there are none.
Card {
    id: root
    title: "Coming up"
    visible: Reminders.upcoming.length > 0

    Repeater {
        model: Reminders.upcoming
        RowLayout {
            required property var modelData
            Layout.fillWidth: true
            spacing: Theme.px(10)
            Icon { name: "clock"; color: Theme.accent; size: Theme.px(14) }
            Txt {
                text: modelData.at
                color: Theme.subtext
                font.family: Theme.mono
                font.pixelSize: Theme.fontSm
            }
            Txt {
                Layout.fillWidth: true
                text: modelData.text
                elide: Text.ElideRight
            }
        }
    }
}
