package idle

import (
	"encoding/binary"
	"fmt"
	"io"
)

// Minimal Wayland wire format: 8-byte header (object id; size<<16 | opcode), then 32-bit aligned args.

const (
	headerSize = 8
	maxMsgSize = 4096
)

var order = binary.NativeEndian

type message struct {
	obj  uint32
	op   uint16
	body []byte
}

func readMessage(r io.Reader) (message, error) {
	var hdr [headerSize]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return message{}, err
	}
	word := order.Uint32(hdr[4:])
	size := int(word >> 16)
	if size < headerSize || size > maxMsgSize || size%4 != 0 {
		return message{}, fmt.Errorf("wayland: bad message size %d", size)
	}
	body := make([]byte, size-headerSize)
	if _, err := io.ReadFull(r, body); err != nil {
		return message{}, err
	}
	return message{obj: order.Uint32(hdr[:4]), op: uint16(word), body: body}, nil
}

// encode builds one message; args are uint32 or string.
func encode(obj uint32, op uint16, args ...any) []byte {
	buf := make([]byte, headerSize, 64)
	for _, a := range args {
		switch v := a.(type) {
		case uint32:
			buf = order.AppendUint32(buf, v)
		case string:
			buf = order.AppendUint32(buf, uint32(len(v)+1))
			buf = append(buf, v...)
			buf = append(buf, make([]byte, 4-len(v)%4)...) // NUL terminator plus padding
		default:
			panic(fmt.Sprintf("wayland: unsupported arg %T", a))
		}
	}
	order.PutUint32(buf[:4], obj)
	order.PutUint32(buf[4:], uint32(len(buf))<<16|uint32(op))
	return buf
}

// args decodes a message body sequentially; the first error sticks.
type args struct {
	b   []byte
	err error
}

func (a *args) uint() uint32 {
	if a.err != nil || len(a.b) < 4 {
		a.fail()
		return 0
	}
	v := order.Uint32(a.b)
	a.b = a.b[4:]
	return v
}

func (a *args) str() string {
	n := int(a.uint())
	if a.err != nil || n == 0 {
		return ""
	}
	padded := (n + 3) &^ 3
	if len(a.b) < padded {
		a.fail()
		return ""
	}
	s := string(a.b[:n-1])
	a.b = a.b[padded:]
	return s
}

func (a *args) fail() {
	if a.err == nil {
		a.err = fmt.Errorf("wayland: truncated message")
	}
}
