package live

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net"
	"sync"
	"time"
)

const (
	maxClients   = 32
	clientBuffer = 8
	writeTimeout = 5 * time.Second
)

// Hub fans state lines out to stream clients; a new client gets the latest line at once.
type Hub struct {
	mu      sync.Mutex
	line    []byte // latest published line, newline-terminated
	key     []byte // line without its timestamp, to detect real changes
	last    State
	shells  int // connections that said they are niriban-shell
	clients map[chan []byte]struct{}
}

// shellHello is the line niriban-shell sends on connecting, so the state can say it is attached.
const shellHello = "hello shell"

func NewHub() *Hub { return &Hub{clients: map[chan []byte]struct{}{}} }

// Publish sends s to every client unless only its timestamp changed; it reports whether it sent.
func (h *Hub) Publish(s State) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.last = s
	return h.send()
}

// send publishes the last state with the shell flag; the caller holds mu.
func (h *Hub) send() bool {
	s := h.last
	s.Shell = h.shells > 0
	line, _ := json.Marshal(s)
	s.At = time.Time{}
	key, _ := json.Marshal(s)
	if bytes.Equal(key, h.key) {
		return false
	}
	h.line, h.key = append(line, '\n'), key
	for c := range h.clients {
		select {
		case c <- h.line:
		default: // too slow: drop it rather than block everyone
			h.drop(c)
		}
	}
	return true
}

// Subscribe returns a channel of state lines, starting with the latest, and a func that ends it; ok is false when full.
func (h *Hub) Subscribe() (lines <-chan []byte, stop func(), ok bool) {
	c, ok := h.join()
	if !ok {
		return nil, nil, false
	}
	return c, func() { h.leave(c) }, true
}

func (h *Hub) join() (chan []byte, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.clients) >= maxClients {
		return nil, false
	}
	c := make(chan []byte, clientBuffer)
	if h.line != nil {
		c <- h.line
	}
	h.clients[c] = struct{}{}
	return c, true
}

func (h *Hub) leave(c chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.drop(c)
}

func (h *Hub) drop(c chan []byte) {
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c)
	}
}

// Serve streams state lines to each connection until ctx ends.
func (h *Hub) Serve(ctx context.Context, ln net.Listener) error {
	go func() { <-ctx.Done(); ln.Close() }()
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		c, ok := h.join()
		if !ok {
			conn.Close()
			continue
		}
		go h.stream(ctx, conn, c)
		go h.listen(conn)
	}
}

// listen reads what a client sends until it closes; only the shell's hello means anything.
func (h *Hub) listen(conn net.Conn) {
	shell := false
	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		if sc.Text() == shellHello && !shell {
			shell = true
			h.shell(1)
		}
	}
	if shell {
		h.shell(-1)
	}
}

func (h *Hub) shell(delta int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.shells += delta
	if h.line != nil {
		h.send()
	}
}

func (h *Hub) stream(ctx context.Context, conn net.Conn, c chan []byte) {
	defer conn.Close()
	defer h.leave(c)
	for {
		select {
		case <-ctx.Done():
			return
		case line, ok := <-c:
			if !ok {
				return
			}
			conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if _, err := conn.Write(line); err != nil {
				return
			}
		}
	}
}
