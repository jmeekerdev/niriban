//go:build live

package sway

import (
	"testing"

	"github.com/jmeekerdev/niriban/internal/wm/wmtest"
)

func TestLive(t *testing.T) {
	s, err := FromEnv()
	if err != nil {
		t.Skip(err)
	}
	wmtest.Live(t, s, func() error { return s.command(`workspace "9"`) })
}
