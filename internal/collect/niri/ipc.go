package niri

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

// Stream is an open Niri event stream.
type Stream struct {
	conn net.Conn
	sc   *bufio.Scanner
}

// OpenStream connects to the Niri socket and requests the event stream.
func OpenStream(ctx context.Context, socket string) (*Stream, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", socket)
	if err != nil {
		return nil, err
	}
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	if err := request(conn, sc, "EventStream", nil); err != nil {
		conn.Close()
		return nil, err
	}
	return &Stream{conn: conn, sc: sc}, nil
}

// Next blocks for the next raw event line.
func (s *Stream) Next() ([]byte, error) {
	if !s.sc.Scan() {
		if err := s.sc.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("niri event stream closed")
	}
	return s.sc.Bytes(), nil
}

// Close ends the stream.
func (s *Stream) Close() error { return s.conn.Close() }

// Request sends one request on a fresh connection and decodes the Ok payload into out (may be nil).
func Request(ctx context.Context, socket string, req any, out any) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", socket)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	return request(conn, sc, req, out)
}

func request(conn net.Conn, sc *bufio.Scanner, req any, out any) error {
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}
	if _, err := conn.Write(append(b, '\n')); err != nil {
		return err
	}
	if !sc.Scan() {
		if err := sc.Err(); err != nil {
			return err
		}
		return fmt.Errorf("niri: no reply")
	}
	var reply struct {
		Ok  json.RawMessage `json:"Ok"`
		Err *string         `json:"Err"`
	}
	if err := json.Unmarshal(sc.Bytes(), &reply); err != nil {
		return fmt.Errorf("niri reply: %w", err)
	}
	if reply.Err != nil {
		return fmt.Errorf("niri: %s", *reply.Err)
	}
	if out != nil {
		return json.Unmarshal(reply.Ok, out)
	}
	return nil
}
