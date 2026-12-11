package sway

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// i3-ipc message types, shared by sway.
const (
	runCommand   uint32 = 0
	subscribe    uint32 = 2
	getTree      uint32 = 4
	getVersion   uint32 = 7
	eventBit     uint32 = 1 << 31
	maxPayload          = 64 << 20
	requestLimit        = 5 * time.Second
)

var magic = []byte("i3-ipc")

// conn is one i3-ipc connection; requests on it must not overlap.
type conn struct{ c net.Conn }

func dial(ctx context.Context, socket string) (*conn, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", socket)
	if err != nil {
		return nil, err
	}
	return &conn{c}, nil
}

func (c *conn) send(typ uint32, payload []byte) error {
	msg := make([]byte, 0, 14+len(payload))
	msg = append(msg, magic...)
	msg = binary.LittleEndian.AppendUint32(msg, uint32(len(payload)))
	msg = binary.LittleEndian.AppendUint32(msg, typ)
	_, err := c.c.Write(append(msg, payload...))
	return err
}

// read returns the next message: a reply, or an event when typ has eventBit set.
func (c *conn) read() (uint32, []byte, error) {
	head := make([]byte, 14)
	if _, err := io.ReadFull(c.c, head); err != nil {
		return 0, nil, err
	}
	if string(head[:6]) != string(magic) {
		return 0, nil, errors.New("sway: bad ipc magic")
	}
	n := binary.LittleEndian.Uint32(head[6:])
	if n > maxPayload {
		return 0, nil, fmt.Errorf("sway: %d byte ipc message", n)
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(c.c, body); err != nil {
		return 0, nil, err
	}
	return binary.LittleEndian.Uint32(head[10:]), body, nil
}

// request sends one message and decodes its reply into out, skipping any events in between.
func (c *conn) request(typ uint32, payload []byte, out any) error {
	c.c.SetDeadline(time.Now().Add(requestLimit))
	defer c.c.SetDeadline(time.Time{})
	if err := c.send(typ, payload); err != nil {
		return err
	}
	for {
		got, body, err := c.read()
		if err != nil {
			return err
		}
		if got&eventBit != 0 {
			continue
		}
		if got != typ {
			return fmt.Errorf("sway: reply type %d to request %d", got, typ)
		}
		return json.Unmarshal(body, out)
	}
}

func (c *conn) Close() error { return c.c.Close() }
