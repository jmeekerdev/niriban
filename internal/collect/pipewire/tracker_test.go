package pipewire

import (
	"encoding/json"
	"reflect"
	"testing"
)

func chunk(t *testing.T, s string) []object {
	t.Helper()
	var objs []object
	if err := json.Unmarshal([]byte(s), &objs); err != nil {
		t.Fatal(err)
	}
	return objs
}

const (
	braveMic  = `{"id":80,"type":"PipeWire:Interface:Node","info":{"props":{"media.class":"Stream/Input/Audio","application.process.binary":"brave","application.name":"Brave"}}}`
	chromeMic = `{"id":81,"type":"PipeWire:Interface:Node","info":{"props":{"media.class":"Stream/Input/Audio","application.name":"Google Chrome"}}}`
	playback  = `{"id":82,"type":"PipeWire:Interface:Node","info":{"props":{"media.class":"Stream/Output/Audio","application.process.binary":"spotify"}}}`
	device    = `{"id":40,"type":"PipeWire:Interface:Node","info":{"props":{"media.class":"Audio/Source","node.name":"alsa_input.usb"}}}`
)

func TestTrackerReportsAppsStartingAndStoppingCapture(t *testing.T) {
	var tr Tracker
	got := tr.Apply(chunk(t, `[`+device+`,`+playback+`,`+braveMic+`]`), true)
	if want := []Change{{"brave", true}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("initial dump: got %v, want %v", got, want)
	}
	// A second stream of the same app and an update without props change nothing.
	got = tr.Apply(chunk(t, `[{"id":83,"type":"PipeWire:Interface:Node","info":{"props":{"media.class":"Stream/Input/Audio","application.process.binary":"brave"}}},
		{"id":80,"type":"PipeWire:Interface:Node","info":{"state":"running"}}]`), false)
	if len(got) != 0 {
		t.Fatalf("second stream: got %v", got)
	}
	if got = tr.Apply(chunk(t, `[{"id":80,"info":null}]`), false); len(got) != 0 {
		t.Fatalf("one of two streams gone: got %v", got)
	}
	got = tr.Apply(chunk(t, `[{"id":83,"info":null},`+chromeMic+`]`), false)
	if want := []Change{{"brave", false}, {"google-chrome", true}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("switch apps: got %v, want %v", got, want)
	}
}

func TestTrackerFullDumpReplacesState(t *testing.T) {
	var tr Tracker
	tr.Apply(chunk(t, `[`+braveMic+`]`), true)
	// pw-dump restarted: its first chunk is the whole graph, so brave's stream is gone.
	got := tr.Apply(chunk(t, `[`+device+`]`), true)
	if want := []Change{{"brave", false}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
