// Package emit is the tiny client hooks use to send events to the daemon. It must stay fast and silent.
package emit

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/procfs"
)

const dialTimeout = 250 * time.Millisecond

// MaxAncestors bounds the parent-PID chain sent with shell and Claude events.
const MaxAncestors = 16

// Send writes events as NDJSON to the first socket that accepts a connection.
func Send(sockets []string, evs ...event.Wire) error {
	var payload []byte
	for _, e := range evs {
		b, err := json.Marshal(e)
		if err != nil {
			return err
		}
		payload = append(append(payload, b...), '\n')
	}
	var errs []error
	for _, s := range sockets {
		conn, err := net.DialTimeout("unix", s, dialTimeout)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		conn.SetWriteDeadline(time.Now().Add(dialTimeout))
		_, err = conn.Write(payload)
		conn.Close()
		return err
	}
	return errors.Join(errs...)
}

// Env is the process context attached to shell and Claude events.
type Env struct {
	Cwd  string
	Host string
	User string
	Task string
}

// CurrentEnv reads the calling process's context.
func CurrentEnv() Env {
	e := Env{Task: os.Getenv("NIRIBAN_TASK")}
	e.Cwd, _ = os.Getwd()
	e.Host, _ = os.Hostname()
	if u, err := user.Current(); err == nil {
		e.User = u.Username
	} else {
		e.User = os.Getenv("USER")
	}
	return e
}

// RepoName returns the base name of the git work tree containing dir, or "".
func RepoName(dir string) string {
	for d := dir; d != "" && d != "/"; d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return filepath.Base(d)
		}
	}
	return ""
}

func (e Env) fields(cwd string) map[string]any {
	if cwd == "" {
		cwd = e.Cwd
	}
	m := map[string]any{"cwd": cwd}
	if r := RepoName(cwd); r != "" {
		m["repo"] = r
	}
	if e.Task != "" {
		m["task"] = e.Task
	}
	return m
}

func ancestorsOf(pid int) []int {
	if pid <= 0 {
		return nil
	}
	return procfs.Ancestors(pid, MaxAncestors)
}

func now() int64 { return time.Now().UnixMilli() }
