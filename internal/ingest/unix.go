package ingest

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
)

const (
	maxLineBytes = 64 << 10
	connIdle     = 10 * time.Second
	maxConns     = 32
)

// SocketSpec describes how to create a listening socket.
type SocketSpec struct {
	Path     string
	Mode     os.FileMode
	DirMode  os.FileMode // applied when the directory is created; 0 means the directory must already exist
	GroupDir bool        // chown the socket to the directory's group
}

// Listen creates the socket at spec.Path, replacing a stale one.
func Listen(spec SocketSpec) (*net.UnixListener, error) {
	dir := filepath.Dir(spec.Path)
	if spec.DirMode != 0 {
		if err := os.MkdirAll(dir, spec.DirMode); err != nil {
			return nil, err
		}
	}
	dirInfo, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if err := removeStale(spec.Path); err != nil {
		return nil, err
	}
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: spec.Path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	ln.SetUnlinkOnClose(true)
	if spec.GroupDir {
		gid := int(dirInfo.Sys().(*syscall.Stat_t).Gid)
		if err := os.Chown(spec.Path, -1, gid); err != nil {
			ln.Close()
			return nil, fmt.Errorf("chown %s to group %d (are you in that group, or is the dir setgid?): %w", spec.Path, gid, err)
		}
	}
	if err := os.Chmod(spec.Path, spec.Mode); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}

// removeStale deletes an existing socket nobody is listening on; a live one is an error.
func removeStale(path string) error {
	st, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if st.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("%s exists and is not a socket", path)
	}
	if c, err := net.DialTimeout("unix", path, 200*time.Millisecond); err == nil {
		c.Close()
		return fmt.Errorf("%s: another daemon is already listening", path)
	}
	return os.Remove(path)
}

// ServeUnix accepts one-way NDJSON connections until ctx ends. Nothing is ever written back.
// It returns only after every connection handler has finished.
func (in *Ingester) ServeUnix(ctx context.Context, ln *net.UnixListener, p Policy) error {
	stop := context.AfterFunc(ctx, func() { ln.Close() })
	defer stop()
	var wg sync.WaitGroup
	defer wg.Wait()
	sem := make(chan struct{}, maxConns)
	for {
		conn, err := ln.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		select {
		case sem <- struct{}{}:
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				closeOnCancel := context.AfterFunc(ctx, func() { conn.Close() })
				defer closeOnCancel()
				in.handleConn(conn, p)
			}()
		default:
			conn.Close()
		}
	}
}

func (in *Ingester) handleConn(conn *net.UnixConn, p Policy) {
	defer conn.Close()
	conn.CloseWrite()
	uid, err := peerUID(conn)
	if err != nil {
		in.log.Warn("peercred failed", "listener", p.Name, "err", err)
		return
	}
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 4096), maxLineBytes)
	for {
		conn.SetReadDeadline(time.Now().Add(connIdle))
		if !sc.Scan() {
			break
		}
		if len(sc.Bytes()) == 0 {
			continue
		}
		var w event.Wire
		if err := json.Unmarshal(sc.Bytes(), &w); err != nil {
			in.rejected.Add(1)
			in.log.Debug("bad json", "listener", p.Name, "uid", uid, "err", err)
			continue
		}
		if err := in.Accept(p, w, uid); err != nil {
			in.log.Debug("rejected", "listener", p.Name, "uid", uid, "err", err)
		}
	}
	if err := sc.Err(); err != nil {
		in.log.Debug("connection ended", "listener", p.Name, "uid", uid, "err", err)
	}
}

func peerUID(conn *net.UnixConn) (int, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, err
	}
	var cred *syscall.Ucred
	var credErr error
	if err := raw.Control(func(fd uintptr) {
		cred, credErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return 0, err
	}
	if credErr != nil {
		return 0, credErr
	}
	return int(cred.Uid), nil
}
