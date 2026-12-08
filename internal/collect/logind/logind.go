// Package logind records lock, unlock, suspend and resume from systemd-logind's D-Bus signals.
package logind

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/jmeekerdev/niriban/internal/event"
	"github.com/jmeekerdev/niriban/internal/retry"
)

const (
	busName      = "org.freedesktop.login1"
	managerPath  = dbus.ObjectPath("/org/freedesktop/login1")
	managerIface = "org.freedesktop.login1.Manager"
	userIface    = "org.freedesktop.login1.User"
	sessionIface = "org.freedesktop.login1.Session"
	propsIface   = "org.freedesktop.DBus.Properties"
)

// Watcher follows the user's graphical session and emits idle lock/unlock/sleep/wake events.
type Watcher struct {
	Address string // bus address; empty means the system bus
	UID     int
	Log     *slog.Logger
	tracker Tracker // kept across reconnects so a still-locked session isn't reported twice
}

// Run watches logind, reconnecting with backoff, until ctx ends.
func (w *Watcher) Run(ctx context.Context, out chan<- event.Event) {
	retry.Loop(ctx, w.Log, "logind", func(ctx context.Context) error { return w.watch(ctx, out) })
}

func connect(ctx context.Context, address string) (*dbus.Conn, error) {
	if address == "" {
		conn, err := dbus.ConnectSystemBus(dbus.WithContext(ctx))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, retry.Permanent(fmt.Errorf("no system bus: %w", err))
		}
		return conn, err
	}
	return dbus.Connect(address, dbus.WithContext(ctx))
}

// Status reports the user's graphical session and whether logind considers it locked.
func Status(ctx context.Context, address string, uid int) (dbus.ObjectPath, bool, error) {
	conn, err := connect(ctx, address)
	if err != nil {
		return "", false, err
	}
	defer conn.Close()
	session, err := GraphicalSession(conn, uid)
	if err != nil {
		return "", false, err
	}
	locked, err := lockedHint(conn, session)
	return session, locked, err
}

func (w *Watcher) watch(ctx context.Context, out chan<- event.Event) error {
	conn, err := connect(ctx, w.Address)
	if err != nil {
		return err
	}
	defer conn.Close()
	session, err := GraphicalSession(conn, w.UID)
	if err != nil {
		return err
	}
	signals := make(chan *dbus.Signal, 16)
	conn.Signal(signals)
	matches := [][]dbus.MatchOption{
		{dbus.WithMatchObjectPath(managerPath), dbus.WithMatchInterface(managerIface), dbus.WithMatchMember("PrepareForSleep")},
		{dbus.WithMatchObjectPath(session), dbus.WithMatchInterface(sessionIface)},
		{dbus.WithMatchObjectPath(session), dbus.WithMatchInterface(propsIface), dbus.WithMatchMember("PropertiesChanged")},
	}
	for _, m := range matches {
		if err := conn.AddMatchSignalContext(ctx, m...); err != nil {
			return err
		}
	}
	// Read the current state only after subscribing, so no change is missed in between.
	locked, err := lockedHint(conn, session)
	if err != nil {
		return err
	}
	w.send(ctx, out, w.tracker.Lock(locked))
	w.Log.Info("watching logind", "session", session)

	for {
		select {
		case <-ctx.Done():
			return nil
		case sig, ok := <-signals:
			if !ok {
				return errors.New("system bus connection closed")
			}
			w.send(ctx, out, w.handle(conn, session, sig))
		}
	}
}

// handle maps one signal to an event kind, or "" when it changes nothing.
func (w *Watcher) handle(conn *dbus.Conn, session dbus.ObjectPath, sig *dbus.Signal) string {
	switch {
	case sig.Name == managerIface+".PrepareForSleep" && len(sig.Body) == 1:
		if start, ok := sig.Body[0].(bool); ok {
			return w.tracker.Sleep(start)
		}
	case sig.Path != session:
		return ""
	case sig.Name == sessionIface+".Lock":
		return w.tracker.Lock(true)
	case sig.Name == sessionIface+".Unlock":
		return w.tracker.Lock(false)
	case sig.Name == propsIface+".PropertiesChanged":
		if locked, ok := changedLockedHint(conn, session, sig); ok {
			return w.tracker.Lock(locked)
		}
	}
	return ""
}

func (w *Watcher) send(ctx context.Context, out chan<- event.Event, kind string) {
	if kind == "" {
		return
	}
	e := event.Event{TS: time.Now(), Source: "idle", Kind: kind, UID: w.UID, Data: map[string]any{}}
	select {
	case out <- e:
	case <-ctx.Done():
	}
}

// GraphicalSession returns the object path of the user's display session.
func GraphicalSession(conn *dbus.Conn, uid int) (dbus.ObjectPath, error) {
	var user dbus.ObjectPath
	if err := conn.Object(busName, managerPath).Call(managerIface+".GetUser", 0, uint32(uid)).Store(&user); err != nil {
		return "", fmt.Errorf("logind GetUser: %w", err)
	}
	v, err := conn.Object(busName, user).GetProperty(userIface + ".Display")
	if err != nil {
		return "", fmt.Errorf("logind user Display: %w", err)
	}
	var disp struct {
		ID   string
		Path dbus.ObjectPath
	}
	if err := dbus.Store([]any{v.Value()}, &disp); err != nil {
		return "", fmt.Errorf("logind user Display: %w", err)
	}
	if disp.Path == "" || disp.Path == "/" {
		return "", errors.New("user has no graphical session")
	}
	return disp.Path, nil
}

func lockedHint(conn *dbus.Conn, session dbus.ObjectPath) (bool, error) {
	v, err := conn.Object(busName, session).GetProperty(sessionIface + ".LockedHint")
	if err != nil {
		return false, fmt.Errorf("logind LockedHint: %w", err)
	}
	locked, ok := v.Value().(bool)
	if !ok {
		return false, fmt.Errorf("logind LockedHint: unexpected %s", v.Signature())
	}
	return locked, nil
}

// changedLockedHint extracts LockedHint from a PropertiesChanged signal, re-reading it if only invalidated.
func changedLockedHint(conn *dbus.Conn, session dbus.ObjectPath, sig *dbus.Signal) (bool, bool) {
	if len(sig.Body) != 3 || sig.Body[0] != sessionIface {
		return false, false
	}
	if changed, ok := sig.Body[1].(map[string]dbus.Variant); ok {
		if v, ok := changed["LockedHint"]; ok {
			locked, ok := v.Value().(bool)
			return locked, ok
		}
	}
	if invalidated, ok := sig.Body[2].([]string); ok {
		for _, name := range invalidated {
			if name == "LockedHint" {
				locked, err := lockedHint(conn, session)
				return locked, err == nil
			}
		}
	}
	return false, false
}
