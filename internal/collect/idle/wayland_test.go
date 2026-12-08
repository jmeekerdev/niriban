package idle

import (
	"bufio"
	"bytes"
	"context"
	"net"
	"path/filepath"
	"testing"
	"time"
)

func TestWireRoundTrip(t *testing.T) {
	for _, s := range []string{"", "abc", "wl_seat", "abcd"} {
		raw := encode(7, 3, uint32(42), s, uint32(9))
		if len(raw)%4 != 0 {
			t.Fatalf("unaligned message for %q", s)
		}
		m, err := readMessage(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		a := args{b: m.body}
		if m.obj != 7 || m.op != 3 || a.uint() != 42 || a.str() != s || a.uint() != 9 || a.err != nil {
			t.Fatalf("round trip failed for %q: %+v", s, m)
		}
	}
	a := args{b: []byte{1, 0}}
	a.uint()
	if a.err == nil {
		t.Fatal("truncated body not detected")
	}
}

// fakeCompositor speaks just enough Wayland to serve the registry and an idle notification.
type fakeCompositor struct {
	notifierVersion uint32
	gotTimeout      chan uint32
	conn            chan net.Conn
}

func startFake(t *testing.T, notifierVersion uint32) (string, *fakeCompositor) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "wayland-test")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	f := &fakeCompositor{notifierVersion: notifierVersion, gotTimeout: make(chan uint32, 1), conn: make(chan net.Conn, 1)}
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		f.serve(c)
	}()
	return path, f
}

func (f *fakeCompositor) serve(c net.Conn) {
	r := bufio.NewReader(c)
	var registry uint32
	binds := map[uint32]string{}
	for {
		m, err := readMessage(r)
		if err != nil {
			return
		}
		a := args{b: m.body}
		switch {
		case m.obj == displayID && m.op == opDisplayGetRegistry:
			registry = a.uint()
			c.Write(encode(registry, evGlobal, uint32(1), "wl_compositor", uint32(6)))
			c.Write(encode(registry, evGlobal, uint32(2), seatInterface, uint32(9)))
			c.Write(encode(registry, evGlobal, uint32(3), notifierInterface, f.notifierVersion))
		case m.obj == displayID && m.op == opDisplaySync:
			c.Write(encode(a.uint(), evCallbackDone, uint32(0)))
		case m.obj == registry && m.op == opRegistryBind:
			a.uint()
			iface := a.str()
			a.uint()
			binds[a.uint()] = iface
		case binds[m.obj] == notifierInterface && m.op == opGetInputIdleNotification:
			id, ms, seat := a.uint(), a.uint(), a.uint()
			if binds[seat] != seatInterface {
				c.Write(encode(displayID, evDisplayError, m.obj, uint32(0), "bad seat"))
				return
			}
			f.gotTimeout <- ms
			c.Write(encode(id, evIdled))
			c.Write(encode(id, evResumed))
			f.conn <- c
		}
	}
}

func TestWatchReportsInputIdleTransitions(t *testing.T) {
	sock, f := startFake(t, 2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	changes := make(chan bool, 4)
	done := make(chan error, 1)
	go func() { done <- Watch(ctx, sock, 90*time.Second, func(idle bool) { changes <- idle }) }()

	if ms := <-f.gotTimeout; ms != 90000 {
		t.Fatalf("timeout sent: %d ms", ms)
	}
	for _, want := range []bool{true, false} {
		select {
		case got := <-changes:
			if got != want {
				t.Fatalf("got idle=%v want %v", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no transition")
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Watch after cancel: %v", err)
	}
}

func TestWatchRejectsVersion1(t *testing.T) {
	sock, _ := startFake(t, 1)
	err := Watch(context.Background(), sock, time.Minute, func(bool) {})
	if err != ErrUnsupported {
		t.Fatalf("err=%v", err)
	}
}

func TestProbeAndDisconnect(t *testing.T) {
	sock, _ := startFake(t, 2)
	v, err := Probe(context.Background(), sock)
	if err != nil || v != 2 {
		t.Fatalf("probe: %d %v", v, err)
	}

	sock2, f := startFake(t, 2)
	done := make(chan error, 1)
	go func() { done <- Watch(context.Background(), sock2, time.Minute, func(bool) {}) }()
	(<-f.conn).Close() // compositor goes away
	if err := <-done; err == nil {
		t.Fatal("disconnect not reported")
	}
}
