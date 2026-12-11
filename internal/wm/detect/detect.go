// Package detect picks the compositor backend for this session.
package detect

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jmeekerdev/niriban/internal/wm"
	"github.com/jmeekerdev/niriban/internal/wm/hyprland"
	"github.com/jmeekerdev/niriban/internal/wm/niri"
	"github.com/jmeekerdev/niriban/internal/wm/sway"
)

type backend struct {
	name string
	open func(getenv func(string) string) (wm.Compositor, error)
}

var backends = []backend{
	{"niri", func(g func(string) string) (wm.Compositor, error) { return found(niri.FromEnvFunc(g)) }},
	{"sway", func(g func(string) string) (wm.Compositor, error) { return found(sway.FromEnvFunc(g)) }},
	{"hyprland", func(g func(string) string) (wm.Compositor, error) { return found(hyprland.FromEnvFunc(g)) }},
}

// found keeps a failed lookup's typed nil pointer out of the interface.
func found[T wm.Compositor](c T, err error) (wm.Compositor, error) {
	if err != nil {
		return nil, err
	}
	return c, nil
}

// Find returns the compositor named by pref (a config.Compositors value); "auto" picks the one
// XDG_CURRENT_DESKTOP names, else the first whose socket is in the environment. "none" returns nil, nil.
func Find(pref string, getenv func(string) string) (wm.Compositor, error) {
	switch pref {
	case "none":
		return nil, nil
	case "auto", "":
	default:
		for _, b := range backends {
			if b.name == pref {
				return b.open(getenv)
			}
		}
		return nil, fmt.Errorf("unknown compositor %q", pref)
	}
	for _, desktop := range strings.Split(strings.ToLower(getenv("XDG_CURRENT_DESKTOP")), ":") {
		for _, b := range backends {
			if b.name == desktop {
				if c, err := b.open(getenv); err == nil {
					return c, nil
				}
			}
		}
	}
	for _, b := range backends {
		if c, err := b.open(getenv); err == nil {
			return c, nil
		}
	}
	return nil, errors.New("no supported compositor found: niriban needs NIRI_SOCKET, SWAYSOCK or HYPRLAND_INSTANCE_SIGNATURE " +
		"(is the compositor's environment imported into the systemd user session?)")
}
