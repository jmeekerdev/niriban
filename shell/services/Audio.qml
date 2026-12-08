pragma Singleton
import Quickshell
import Quickshell.Services.Pipewire
import QtQuick

// Default PipeWire sink and source: volume, mute, device choice; emits `changed` for the OSD.
Singleton {
    id: root

    readonly property var sink: Pipewire.defaultAudioSink
    readonly property var source: Pipewire.defaultAudioSource
    readonly property real volume: sink?.audio?.volume ?? 0
    readonly property bool muted: sink?.audio?.muted ?? true
    readonly property real micVolume: source?.audio?.volume ?? 0
    readonly property bool micMuted: source?.audio?.muted ?? true
    readonly property var sinks: Pipewire.nodes.values.filter(n => n.isSink && !n.isStream && n.audio)
    readonly property var sources: Pipewire.nodes.values.filter(n => !n.isSink && !n.isStream && n.audio && !(n.name ?? "").endsWith(".monitor"))
    readonly property string icon: muted || volume <= 0.001 ? "vol-mute" : volume < 0.45 ? "vol-low" : "vol-high"

    signal changed()

    PwObjectTracker {
        objects: [root.sink, root.source].filter(n => n)
    }

    function setVolume(v) {
        if (!sink?.audio) return;
        sink.audio.muted = false;
        sink.audio.volume = Math.max(0, Math.min(1.5, v));
    }
    function nudge(delta) { setVolume(volume + delta); }
    function toggleMute() { if (sink?.audio) sink.audio.muted = !sink.audio.muted; }
    function setMic(v) { if (source?.audio) { source.audio.muted = false; source.audio.volume = Math.max(0, Math.min(1.5, v)); } }
    function toggleMic() { if (source?.audio) source.audio.muted = !source.audio.muted; }
    function nodeName(n) { return n?.description || n?.nickname || n?.name || "Unknown"; }

    // Only user-visible changes after start-up raise the OSD.
    property bool settled: false
    Timer { interval: 1500; running: true; onTriggered: root.settled = true }
    onVolumeChanged: if (settled) changed()
    onMutedChanged: if (settled) changed()
}
