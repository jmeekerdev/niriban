package logind

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"

	"github.com/jmeekerdev/niriban/internal/event"
)

const testUID = 4242

// busConfig is a minimal, hermetic bus: no system includes, everything allowed.
const busConfig = `<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig>
  <type>session</type>
  <listen>unix:dir=%s</listen>
  <auth>EXTERNAL</auth>
  <policy context="default">
    <allow send_destination="*" eavesdrop="true"/>
    <allow eavesdrop="true"/>
    <allow own="*"/>
  </policy>
</busconfig>
`

// privateBus starts a throwaway dbus-daemon and returns its address.
func privateBus(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("dbus-daemon not installed")
	}
	dir := t.TempDir()
	conf := filepath.Join(dir, "bus.conf")
	if err := os.WriteFile(conf, []byte(fmt.Sprintf(busConfig, dir)), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("dbus-daemon", "--config-file="+conf, "--nofork", "--nopidfile", "--print-address")
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	addr, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(addr)
}

type fakeManager struct{ user dbus.ObjectPath }

func (m fakeManager) GetUser(uid uint32) (dbus.ObjectPath, *dbus.Error) { return m.user, nil }

type display struct {
	ID   string
	Path dbus.ObjectPath
}

// fakeLogind exports just enough of org.freedesktop.login1 for the watcher.
type fakeLogind struct {
	conn    *dbus.Conn
	session dbus.ObjectPath
	props   *prop.Properties
}

func newFakeLogind(t *testing.T, addr string, locked bool) *fakeLogind {
	t.Helper()
	conn, err := dbus.Connect(addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	user := dbus.ObjectPath("/org/freedesktop/login1/user/_4242")
	f := &fakeLogind{conn: conn, session: "/org/freedesktop/login1/session/_7"}
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(conn.Export(fakeManager{user}, managerPath, managerIface))
	_, err = prop.Export(conn, user, prop.Map{userIface: {
		"Display": {Value: display{"7", f.session}, Emit: prop.EmitFalse},
	}})
	must(err)
	f.props, err = prop.Export(conn, f.session, prop.Map{sessionIface: {
		"LockedHint": {Value: locked, Emit: prop.EmitTrue},
	}})
	must(err)
	reply, err := conn.RequestName(busName, dbus.NameFlagDoNotQueue)
	must(err)
	if reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatal("could not own", busName)
	}
	return f
}

func (f *fakeLogind) emit(t *testing.T, path dbus.ObjectPath, member string, args ...any) {
	t.Helper()
	if err := f.conn.Emit(path, member, args...); err != nil {
		t.Fatal(err)
	}
}

func next(t *testing.T, ch <-chan event.Event) string {
	t.Helper()
	select {
	case e := <-ch:
		if e.Source != "idle" || e.UID != testUID {
			t.Fatalf("unexpected event %+v", e)
		}
		return e.Kind
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for event")
	}
	return ""
}

func TestWatcherTranslatesLogindSignals(t *testing.T) {
	addr := privateBus(t)
	f := newFakeLogind(t, addr, true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan event.Event, 16)
	w := &Watcher{Address: addr, UID: testUID, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	go w.Run(ctx, out)

	if k := next(t, out); k != "lock" {
		t.Fatalf("initial LockedHint: got %q", k)
	}
	f.props.SetMust(sessionIface, "LockedHint", false)
	want := func(kind string) {
		t.Helper()
		if k := next(t, out); k != kind {
			t.Fatalf("got %q, want %q", k, kind)
		}
	}
	want("unlock")
	f.emit(t, f.session, sessionIface+".Lock")
	want("lock")
	f.props.SetMust(sessionIface, "LockedHint", true) // same state: no event
	f.emit(t, f.session, sessionIface+".Unlock")
	want("unlock")
	f.emit(t, managerPath, managerIface+".PrepareForSleep", true)
	want("sleep")
	f.emit(t, managerPath, managerIface+".PrepareForSleep", false)
	want("wake")
	f.emit(t, "/org/freedesktop/login1/session/_9", sessionIface+".Lock") // another session
	select {
	case e := <-out:
		t.Fatalf("unexpected extra event %+v", e)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestStatusReadsSessionAndLock(t *testing.T) {
	addr := privateBus(t)
	f := newFakeLogind(t, addr, true)
	session, locked, err := Status(context.Background(), addr, testUID)
	if err != nil || session != f.session || !locked {
		t.Fatalf("Status = %q %v %v", session, locked, err)
	}
}
