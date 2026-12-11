package detect

import "testing"

func env(kv map[string]string) func(string) string { return func(k string) string { return kv[k] } }

func TestFindPicksTheRunningCompositor(t *testing.T) {
	cases := []struct {
		pref string
		env  map[string]string
		want string
	}{
		{"auto", map[string]string{"NIRI_SOCKET": "/run/niri.sock"}, "niri"},
		{"auto", map[string]string{"SWAYSOCK": "/run/sway.sock"}, "sway"},
		{"auto", map[string]string{"HYPRLAND_INSTANCE_SIGNATURE": "abc", "XDG_RUNTIME_DIR": "/run/user/1"}, "hyprland"},
		// a nested session inherits the outer one's socket; the desktop name says which one this is
		{"auto", map[string]string{"NIRI_SOCKET": "/n", "SWAYSOCK": "/s", "XDG_CURRENT_DESKTOP": "sway"}, "sway"},
		{"auto", map[string]string{"NIRI_SOCKET": "/n", "HYPRLAND_INSTANCE_SIGNATURE": "abc", "XDG_CURRENT_DESKTOP": "Hyprland"}, "hyprland"},
		{"sway", map[string]string{"NIRI_SOCKET": "/n", "SWAYSOCK": "/s"}, "sway"},
	}
	for _, c := range cases {
		got, err := Find(c.pref, env(c.env))
		if err != nil || got == nil || got.Name() != c.want {
			t.Errorf("%s %v: got %v, %v; want %s", c.pref, c.env, got, err, c.want)
		}
	}
}

func TestFindExplainsWhatIsMissing(t *testing.T) {
	for _, pref := range []string{"auto", "niri", "sway", "hyprland"} {
		if c, err := Find(pref, env(nil)); err == nil {
			t.Errorf("%s: found %v with an empty environment", pref, c)
		}
	}
	if c, err := Find("none", env(map[string]string{"NIRI_SOCKET": "/n"})); c != nil || err != nil {
		t.Errorf("none: %v %v", c, err)
	}
}
