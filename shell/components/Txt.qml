import QtQuick
import qs.services

// Text in the shell's font and colours.
Text {
    color: Theme.text
    font.family: Theme.font
    font.pixelSize: Theme.fontMd
    elide: Text.ElideRight
    verticalAlignment: Text.AlignVCenter
    textFormat: Text.PlainText
    Behavior on color { ColorAnimation { duration: Theme.fast } }
}
