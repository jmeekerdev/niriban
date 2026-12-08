import Quickshell
import Quickshell.Wayland
import QtQuick
import QtQuick.Shapes
import qs.services

// Background layer: the chosen image, or a static aurora drawn from the theme (static to save power).
PanelWindow {
    id: root
    required property var modelData
    screen: modelData
    visible: Settings.s.wallpaperEnabled
    anchors { top: true; bottom: true; left: true; right: true }
    exclusionMode: ExclusionMode.Ignore
    WlrLayershell.layer: WlrLayer.Background
    WlrLayershell.namespace: "niriban-wallpaper"
    color: Theme.bg

    Image {
        id: image
        anchors.fill: parent
        visible: Settings.s.wallpaper !== "" && status === Image.Ready
        source: Settings.s.wallpaper ? "file://" + Settings.s.wallpaper : ""
        fillMode: Image.PreserveAspectCrop
        asynchronous: true
        sourceSize.width: root.width
        sourceSize.height: root.height
    }

    Shape {
        anchors.fill: parent
        visible: !image.visible
        layer.enabled: true
        Glow { cx: 0.18; cy: 0.22; r: 0.55; c: Theme.accent; a: Theme.dark ? 0.30 : 0.22 }
        Glow { cx: 0.86; cy: 0.78; r: 0.6; c: Theme.accent2; a: Theme.dark ? 0.24 : 0.2 }
        Glow { cx: 0.62; cy: 0.12; r: 0.35; c: Theme.info; a: Theme.dark ? 0.12 : 0.12 }
    }

    // Fine diagonal lines add texture without noise.
    Shape {
        anchors.fill: parent
        visible: !image.visible
        opacity: Theme.dark ? 0.035 : 0.05
        layer.enabled: true
        ShapePath {
            strokeColor: Theme.text
            strokeWidth: 1
            fillColor: "transparent"
            PathSvg {
                path: {
                    let d = "";
                    for (let x = -root.height; x < root.width; x += 22) d += `M${x} ${root.height}L${x + root.height} 0`;
                    return d;
                }
            }
        }
    }

    component Glow: ShapePath {
        property real cx
        property real cy
        property real r
        property color c
        property real a
        strokeColor: "transparent"
        fillGradient: RadialGradient {
            centerX: root.width * cx
            centerY: root.height * cy
            centerRadius: Math.max(root.width, root.height) * r
            focalX: centerX
            focalY: centerY
            GradientStop { position: 0; color: Theme.alpha(c, a) }
            GradientStop { position: 0.5; color: Theme.alpha(c, a * 0.35) }
            GradientStop { position: 1; color: Theme.alpha(c, 0) }
        }
        PathRectangle { x: 0; y: 0; width: root.width; height: root.height }
    }
}
