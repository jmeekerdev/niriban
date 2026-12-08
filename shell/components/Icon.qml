import QtQuick
import QtQuick.Shapes
import qs.services
import "../lib/icons.mjs" as I

// A themed line icon from lib/icons.mjs.
Item {
    id: root
    property string name: "info"
    property color color: Theme.text
    property real size: Theme.px(18)
    property real stroke: 1.8
    readonly property var glyph: I.icon(name)

    implicitWidth: size
    implicitHeight: size

    Shape {
        anchors.centerIn: parent
        width: 24
        height: 24
        scale: root.size / 24
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeColor: Theme.alpha(root.color, 0.28)
            strokeWidth: root.stroke
            fillColor: "transparent"
            capStyle: ShapePath.RoundCap
            joinStyle: ShapePath.RoundJoin
            PathSvg { path: root.glyph.dim ?? "" }
        }
        ShapePath {
            strokeColor: root.color
            strokeWidth: root.stroke
            fillColor: "transparent"
            capStyle: ShapePath.RoundCap
            joinStyle: ShapePath.RoundJoin
            PathSvg { path: root.glyph.d }
        }
    }

    Behavior on color { ColorAnimation { duration: Theme.fast } }
}
