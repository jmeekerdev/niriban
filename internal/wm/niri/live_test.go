//go:build live

package niri

import (
	"testing"

	"github.com/jmeekerdev/niriban/internal/wm/wmtest"
)

func TestLive(t *testing.T) {
	n, err := FromEnv()
	if err != nil {
		t.Skip(err)
	}
	wmtest.Live(t, n, func() error { return n.req(action("FocusWorkspaceDown", obj{}), nil) })
}
