package idle

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

// ErrUnsupported means the compositor lacks a seat or ext_idle_notifier_v1 version 2 (input idle).
var ErrUnsupported = errors.New("compositor does not offer ext_idle_notifier_v1 v2")

const (
	displayID = 1

	opDisplaySync        = 0
	opDisplayGetRegistry = 1
	evDisplayError       = 0

	opRegistryBind = 0
	evGlobal       = 0

	evCallbackDone = 0

	opGetInputIdleNotification = 2 // since ext_idle_notifier_v1 version 2
	evIdled                    = 0
	evResumed                  = 1

	notifierInterface = "ext_idle_notifier_v1"
	seatInterface     = "wl_seat"
	inputIdleVersion  = 2
)

// SocketPath resolves the compositor socket the way libwayland does.
func SocketPath() string {
	d := os.Getenv("WAYLAND_DISPLAY")
	if d == "" {
		d = "wayland-0"
	}
	if filepath.IsAbs(d) {
		return d
	}
	return filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), d)
}

type global struct {
	name    uint32
	iface   string
	version uint32
}

type client struct {
	conn   net.Conn
	r      *bufio.Reader
	lastID uint32
}

func dial(ctx context.Context, socket string) (*client, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", socket)
	if err != nil {
		return nil, err
	}
	return &client{conn: conn, r: bufio.NewReader(conn), lastID: displayID}, nil
}

func (c *client) newID() uint32 { c.lastID++; return c.lastID }

func (c *client) send(obj uint32, op uint16, a ...any) error {
	_, err := c.conn.Write(encode(obj, op, a...))
	return err
}

// next reads one event, turning wl_display.error into a Go error.
func (c *client) next() (message, error) {
	m, err := readMessage(c.r)
	if err != nil {
		return m, err
	}
	if m.obj == displayID && m.op == evDisplayError {
		a := args{b: m.body}
		obj, code, msg := a.uint(), a.uint(), a.str()
		return m, fmt.Errorf("wayland error on object %d (code %d): %s", obj, code, msg)
	}
	return m, nil
}

// globals fetches the registry and waits for a sync round trip so the list is complete.
func (c *client) globals() (registry uint32, gs []global, err error) {
	registry = c.newID()
	if err := c.send(displayID, opDisplayGetRegistry, registry); err != nil {
		return 0, nil, err
	}
	callback := c.newID()
	if err := c.send(displayID, opDisplaySync, callback); err != nil {
		return 0, nil, err
	}
	for {
		m, err := c.next()
		if err != nil {
			return 0, nil, err
		}
		switch {
		case m.obj == registry && m.op == evGlobal:
			a := args{b: m.body}
			g := global{name: a.uint(), iface: a.str(), version: a.uint()}
			if a.err != nil {
				return 0, nil, a.err
			}
			gs = append(gs, g)
		case m.obj == callback && m.op == evCallbackDone:
			return registry, gs, nil
		}
	}
}

func find(gs []global, iface string) (global, bool) {
	for _, g := range gs {
		if g.iface == iface {
			return g, true
		}
	}
	return global{}, false
}

// Probe reports the ext_idle_notifier_v1 version the compositor offers (0 if none).
func Probe(ctx context.Context, socket string) (uint32, error) {
	c, err := dial(ctx, socket)
	if err != nil {
		return 0, err
	}
	defer c.conn.Close()
	c.conn.SetDeadline(time.Now().Add(2 * time.Second))
	_, gs, err := c.globals()
	if err != nil {
		return 0, err
	}
	g, _ := find(gs, notifierInterface)
	return g.version, nil
}

// Watch reports input-idle transitions (ignoring idle inhibitors) until ctx ends or the connection drops.
func Watch(ctx context.Context, socket string, timeout time.Duration, onChange func(idle bool)) error {
	c, err := dial(ctx, socket)
	if err != nil {
		return err
	}
	defer c.conn.Close()
	stop := context.AfterFunc(ctx, func() { c.conn.Close() })
	defer stop()

	registry, gs, err := c.globals()
	if err != nil {
		return err
	}
	seatG, okSeat := find(gs, seatInterface)
	notifierG, okNotifier := find(gs, notifierInterface)
	if !okSeat || !okNotifier || notifierG.version < inputIdleVersion {
		return ErrUnsupported
	}

	seat, notifier, notification := c.newID(), c.newID(), c.newID()
	if err := c.send(registry, opRegistryBind, seatG.name, seatInterface, uint32(1), seat); err != nil {
		return err
	}
	if err := c.send(registry, opRegistryBind, notifierG.name, notifierInterface, uint32(inputIdleVersion), notifier); err != nil {
		return err
	}
	ms := uint32(timeout.Milliseconds())
	if err := c.send(notifier, opGetInputIdleNotification, notification, ms, seat); err != nil {
		return err
	}

	for {
		m, err := c.next()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if m.obj != notification {
			continue
		}
		switch m.op {
		case evIdled:
			onChange(true)
		case evResumed:
			onChange(false)
		}
	}
}
