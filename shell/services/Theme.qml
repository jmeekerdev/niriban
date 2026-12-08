pragma Singleton
import Quickshell
import QtQuick
import "../lib/themes.mjs" as T

// Colours, type and motion derived from the chosen theme and settings.
Singleton {
    id: root

    readonly property var names: Object.keys(T.themes)
    readonly property var t: T.themes[Settings.s.theme] ?? T.themes.Nebula
    readonly property bool dark: t.dark

    readonly property color bg: t.bg
    readonly property color base: t.base
    readonly property color mantle: t.mantle
    readonly property color surface: t.surface
    readonly property color surfaceHi: t.surfaceHi
    readonly property color border: t.border
    readonly property color text: t.text
    readonly property color subtext: t.subtext
    readonly property color muted: t.muted
    readonly property color accent: t.accent
    readonly property color accent2: t.accent2
    readonly property color grad: t.grad      // partner of accent in gradients
    readonly property color onAccent: t.onAccent
    readonly property color good: t.good
    readonly property color warn: t.warn
    readonly property color bad: t.bad
    readonly property color info: t.info

    // Translucent panel colours: the glass look, never so faint that text suffers.
    readonly property real glass: Math.max(0.5, Math.min(1, Settings.s.opacity))
    readonly property color panel: alpha(base, glass)
    readonly property color panelStrong: alpha(base, Math.min(1, glass + 0.08))
    readonly property color card: alpha(surface, Math.min(1, glass + 0.04))
    readonly property color hover: alpha(surfaceHi, 0.9)
    readonly property color line: alpha(border, 0.8)
    readonly property color shadow: dark ? "#a0000000" : "#40000000"

    readonly property string font: Settings.s.fontFamily
    readonly property string mono: Settings.s.monoFamily
    readonly property real scale: Settings.s.uiScale
    function px(n) { return Math.round(n * scale); }
    readonly property int fontXs: px(11)
    readonly property int fontSm: px(12.5)
    readonly property int fontMd: px(14)
    readonly property int fontLg: px(17)
    readonly property int fontXl: px(24)
    readonly property int fontHuge: px(72)

    readonly property int radius: px(14)
    readonly property int radiusSm: px(9)
    readonly property int gap: px(8)
    readonly property int pad: px(14)
    readonly property int barHeight: px(38)
    readonly property int barMargin: Settings.s.barFloating ? px(8) : 0

    function anim(ms) { return Settings.s.reduceMotion ? 0 : ms; }
    readonly property int fast: anim(140)
    readonly property int normal: anim(240)
    readonly property int slow: anim(420)

    // Qt.lighter(x, 1) turns colour strings into colour values, so callers may pass either.
    function col(c) { return Qt.lighter(c, 1.0); }
    function alpha(c, a) { const q = col(c); return Qt.rgba(q.r, q.g, q.b, a); }
    function mix(a, b, f) { const p = col(a), q = col(b); return Qt.rgba(p.r + (q.r - p.r) * f, p.g + (q.g - p.g) * f, p.b + (q.b - p.b) * f, p.a + (q.a - p.a) * f); }
    function palette(name) { return T.themes[name]; }
}
