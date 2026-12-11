import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.services
import qs.components

// Title and length for logging an absence as a meeting or drop-in; the length counts from when it began.
ColumnLayout {
    id: root
    required property var prompt
    required property var choice
    readonly property int full: Math.max(1, Math.round(prompt.sec / 60))
    property int minutes: full
    signal back()

    spacing: Theme.px(8)
    function submit() {
        Niriban.answer(prompt.id, choice, title.text, minutes, full);
    }
    Component.onCompleted: title.forceActiveFocus()

    TextField {
        id: title
        Layout.fillWidth: true
        placeholderText: root.choice.id === "meeting" ? "Meeting title (optional)" : "Who or what (optional)"
        leftPadding: Theme.px(10)
        rightPadding: Theme.px(10)
        color: Theme.text
        placeholderTextColor: Theme.muted
        font.family: Theme.font
        font.pixelSize: Theme.fontSm
        background: Rectangle { radius: Theme.radiusSm; color: Theme.card; border.color: parent.activeFocus ? Theme.accent : Theme.line }
        Keys.onReturnPressed: root.submit()
        Keys.onEscapePressed: root.back()
    }
    RowLayout {
        Layout.fillWidth: true
        spacing: Theme.px(8)
        Txt { text: "Length"; font.pixelSize: Theme.fontSm; color: Theme.subtext }
        Stepper {
            value: root.minutes
            step: 5
            min: Math.min(5, root.full)
            max: root.full
            suffix: "m"
            onChanged: v => root.minutes = v
        }
        Txt {
            Layout.fillWidth: true
            text: root.minutes < root.full ? "from the start, of " + root.full + "m" : "all of it"
            font.pixelSize: Theme.fontXs
            color: Theme.muted
            elide: Text.ElideRight
        }
        IconButton { icon: "x"; label: "Back"; onClicked: root.back() }
        IconButton { icon: root.choice.icon; label: "Log"; active: true; onClicked: root.submit() }
    }
}
