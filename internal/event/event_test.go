package event

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func decode(t *testing.T, s string) Wire {
	t.Helper()
	var w Wire
	if err := json.Unmarshal([]byte(s), &w); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestFromWireClampsSkewedTimestamps(t *testing.T) {
	now := time.UnixMilli(1_800_000_000_000)
	near := FromWire(Wire{TSMs: now.Add(-time.Minute).UnixMilli()}, 5, now)
	far := FromWire(Wire{TSMs: now.Add(-time.Hour).UnixMilli()}, 5, now)
	if !near.TS.Equal(now.Add(-time.Minute)) {
		t.Fatalf("near ts replaced: %v", near.TS)
	}
	if !far.TS.Equal(now) || far.UID != 5 || far.Data == nil {
		t.Fatalf("far event: %+v", far)
	}
}

func TestValidateAcceptsKnownFieldsAndNormalisesInts(t *testing.T) {
	w := decode(t, `{"source":"shell","kind":"start","data":{"cmd":"ls","shell_pid":42,"ancestors":[1,2,3]}}`)
	e := FromWire(w, 1000, time.Now())
	if err := Validate(&e); err != nil {
		t.Fatal(err)
	}
	if e.Data["shell_pid"] != int64(42) || e.Data["ancestors"].([]any)[2] != int64(3) {
		t.Fatalf("not normalised: %#v", e.Data)
	}
}

func TestValidateBrowserMedia(t *testing.T) {
	e := FromWire(decode(t, `{"source":"browser","kind":"media","data":{"window_id":1,"tab_id":7,"capturing":true}}`), 0, time.Now())
	if err := Validate(&e); err != nil {
		t.Fatal(err)
	}
	bad := FromWire(decode(t, `{"source":"browser","kind":"media","data":{"capturing":"yes"}}`), 0, time.Now())
	if err := Validate(&bad); err == nil {
		t.Fatal("expected rejection of non-bool capturing")
	}
}

func TestValidateRejects(t *testing.T) {
	cases := map[string]string{
		"unknown source": `{"source":"niri","kind":"focus"}`,
		"unknown kind":   `{"source":"shell","kind":"rm"}`,
		"unknown field":  `{"source":"shell","kind":"start","data":{"evil":"x"}}`,
		"wrong type":     `{"source":"shell","kind":"start","data":{"shell_pid":"42"}}`,
		"fractional int": `{"source":"shell","kind":"start","data":{"shell_pid":4.5}}`,
		"nested object":  `{"source":"claude","kind":"prompt","data":{"prompt":{"a":1}}}`,
		"long string":    `{"source":"claude","kind":"prompt","data":{"prompt":"` + strings.Repeat("a", maxStringLen+1) + `"}}`,
	}
	for name, msg := range cases {
		e := FromWire(decode(t, msg), 0, time.Now())
		if err := Validate(&e); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

// fake assembles credential-shaped test inputs at runtime so the source holds nothing scanners flag.
func fake(parts ...string) string { return strings.Join(parts, "") }

func TestRedactorScrubsSecrets(t *testing.T) {
	r, err := NewRedactor([]string{`placeholder-\d`})
	if err != nil {
		t.Fatal(err)
	}
	userinfo := fake("user", ":", "placeholder", "@")
	cases := map[string]string{
		`curl -H "Authorization: Bearer placeholder"`:                       `curl -H "Authorization: [REDACTED]"`,
		`export API_TOKEN=placeholder && run`:                               `export API_TOKEN=[REDACTED] && run`,
		`tool --password placeholder`:                                       `tool --password [REDACTED]`,
		"git clone https://" + userinfo + "example.com/x/y":                 `git clone https://[REDACTED]@example.com/x/y`,
		"aws " + fake("AK", "IA", strings.Repeat("X", 16)):                  `aws [REDACTED]`,
		"echo " + fake("xo", "xb-", "0000000000-placeholder"):               `echo [REDACTED]`,
		`mysql -u root -pplaceholder db`:                                    `mysql -u root -p[REDACTED] db`,
		`mkdir -p build/out`:                                                `mkdir -p build/out`,
		`git commit -m "fix token handling"`:                                `git commit -m "fix token handling"`,
		`login placeholder-7`:                                               `login [REDACTED]`,
		"jwt " + fake("ey", "J", "aaaaaa.", "ey", "J", "bbbbbb.", "cccccc"): `jwt [REDACTED]`,
	}
	for in, want := range cases {
		if got := r.String(in); got != want {
			t.Errorf("redact(%q)\n got %q\nwant %q", in, got, want)
		}
	}
}

func TestApplyStripsBrowserURLs(t *testing.T) {
	r, _ := NewRedactor(nil)
	e := Event{Source: "browser", Kind: "tab", Data: map[string]any{"url": "https://" + fake("user", ":", "placeholder", "@") + "app.example.com/client/T1/C2?x=1#frag"}}
	r.Apply(&e)
	if e.Data["url"] != "https://app.example.com/client/T1/C2" {
		t.Fatalf("url: %v", e.Data["url"])
	}
}

func TestValidateManual(t *testing.T) {
	for _, s := range []string{
		`{"source":"manual","kind":"start","data":{"label":"Standup","task":"OPS-1","meeting":true}}`,
		`{"source":"manual","kind":"stop"}`,
		`{"source":"manual","kind":"entry","data":{"from_ms":1765180800000,"to_ms":1765184400000,"label":"Call","ignore":false}}`,
	} {
		e := FromWire(decode(t, s), 0, time.Now())
		if err := Validate(&e); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}
