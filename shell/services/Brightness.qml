pragma Singleton
import Quickshell
import Quickshell.Io
import QtQuick

// Laptop backlight through brightnessctl (works without root via logind); hidden when unavailable.
Singleton {
    id: root

    property bool available: false
    property real value: 0
    property int max: 1
    signal changed()

    function set(v) {
        v = Math.max(0.01, Math.min(1, v));
        value = v;
        setter.command = ["brightnessctl", "-q", "-c", "backlight", "set", Math.round(v * 100) + "%"];
        setter.running = true;
        changed();
    }
    function nudge(delta) { if (available) set(value + delta); }

    Process {
        id: reader
        running: true
        command: ["brightnessctl", "-m", "-c", "backlight", "info"]
        stdout: StdioCollector {
            onStreamFinished: {
                // e.g. "intel_backlight,backlight,48000,50%,96000"
                const f = text.trim().split("\n")[0]?.split(",") ?? [];
                if (f.length >= 5) {
                    root.max = Number(f[4]) || 1;
                    root.value = Number(f[2]) / root.max;
                    root.available = true;
                }
            }
        }
    }
    Process { id: setter }

    // Pick up changes from hotkeys bound elsewhere.
    Timer {
        interval: 5000
        running: root.available
        repeat: true
        onTriggered: reader.running = true
    }
}
