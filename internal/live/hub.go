package live

import (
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
	clients map[chan []byte]struct{}
}

func NewHub() *Hub { return &Hub{clients: map[chan []byte]struct{}{}} }

// Publish sends s to every client unless only its timestamp changed; it reports whether it sent.
func (h *Hub) Publish(s State) bool {
	line, _ := json.Marshal(s)
	s.At = time.Time{}
	key, _ := json.Marshal(s)
	h.mu.Lock()
	defer h.mu.Unlock()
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
