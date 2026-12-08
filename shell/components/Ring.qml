import QtQuick
import QtQuick.Shapes
import qs.services

// Circular progress ring with a gradient arc; value is 0–1 (more than 1 wraps with a second lap).
Item {
    id: root
    property real value: 0
    property real thickness: Theme.px(8)
    property color from: Theme.accent
    property color to: Theme.accent2
    property color track: Theme.alpha(Theme.muted, 0.2)
    readonly property real shown: Math.max(0, Math.min(1, value))
    property real animated: shown
    Behavior on animated { NumberAnimation { duration: Theme.slow; easing.type: Easing.OutCubic } }

    Shape {
        anchors.fill: parent
        preferredRendererType: Shape.CurveRenderer
        ShapePath {
            strokeColor: root.track
            strokeWidth: root.thickness
            fillColor: "transparent"
            capStyle: ShapePath.RoundCap
            PathAngleArc {
                centerX: root.width / 2; centerY: root.height / 2
                radiusX: (root.width - root.thickness) / 2; radiusY: radiusX
                startAngle: 0; sweepAngle: 360
            }
        }
        ShapePath {
            strokeWidth: root.thickness
            fillColor: "transparent"
            capStyle: ShapePath.RoundCap
            strokeColor: root.from
            PathAngleArc {
                centerX: root.width / 2; centerY: root.height / 2
                radiusX: (root.width - root.thickness) / 2; radiusY: radiusX
                startAngle: -90; sweepAngle: 360 * root.animated
            }
        }
    }
}
