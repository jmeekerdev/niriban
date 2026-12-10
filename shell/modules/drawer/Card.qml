import QtQuick
import QtQuick.Layouts
import qs.services
import qs.components

// Titled card in the drawer.
Glass {
    id: root
    property string title: ""
    property bool collapsed: false // only the header shows
    property alias headerExtra: extra.data
    default property alias body: col.data
    color: Theme.card
    shadow: false
    Layout.fillWidth: true
    implicitHeight: (collapsed ? 0 : col.implicitHeight + (title ? Theme.px(8) : 0)) + head.implicitHeight + Theme.pad * 2

    RowLayout {
        id: head
        visible: root.title !== ""
        x: Theme.pad
        y: Theme.pad
        width: parent.width - Theme.pad * 2
        SectionLabel { text: root.title; Layout.fillWidth: true }
        Row { id: extra; spacing: Theme.px(4) }
    }
    ColumnLayout {
        id: col
        visible: !root.collapsed
        x: Theme.pad
        y: root.title ? head.y + head.implicitHeight + Theme.px(8) : Theme.pad
        width: parent.width - Theme.pad * 2
        spacing: Theme.px(8)
    }
}
