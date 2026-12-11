//go:build live

package hyprland

import (
	"testing"

	"github.com/jmeekerdev/niriban/internal/wm/wmtest"
)

func TestLive(t *testing.T) {
	h, err := FromEnv()
	if err != nil {
		t.Skip(err)
	}
	wmtest.Live(t, h, func() error { return h.dispatch("workspace 9", "hl.dsp.focus({workspace = 9})") })
}
