import QtQuick
import QtQuick.Layouts
import qs.services

// Minus / value / plus control; `zeroText` labels 0 (e.g. "Off").
RowLayout {
    id: root
    property real value: 0
    property real step: 1
    property real min: 0
    property real max: 999
    property string suffix: ""
    property string zeroText: ""
    signal changed(real value)
    spacing: Theme.px(4)

    IconButton { icon: "chev-l"; iconSize: Theme.px(14); implicitHeight: Theme.px(26); onClicked: root.changed(Math.max(root.min, root.value - root.step)) }
    Txt {
        Layout.preferredWidth: Theme.px(64)
        horizontalAlignment: Text.AlignHCenter
        text: root.value === 0 && root.zeroText ? root.zeroText : root.value + root.suffix
        font.weight: Font.DemiBold
        font.pixelSize: Theme.fontSm
    }
    IconButton { icon: "chev-r"; iconSize: Theme.px(14); implicitHeight: Theme.px(26); onClicked: root.changed(Math.min(root.max, root.value + root.step)) }
}
