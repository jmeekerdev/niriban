package niri

import (
	"bufio"
	"context"
	"io"
	"net"
	"path/filepath"
	"testing"

	"github.com/jmeekerdev/niriban/internal/wm"
)

// fakeSocket answers EventStream with the given lines, then holds the connection open.
func fakeSocket(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "niri.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		if req, _ := bufio.NewReader(conn).ReadString('\n'); req != "\"EventStream\"\n" {
			conn.Close()
			return
		}
		io.WriteString(conn, `{"Ok":"Handled"}`+"\n")
		for _, l := range lines {
			io.WriteString(conn, l+"\n")
		}
	}()
	return path
}

func TestEventsDecodeTheStream(t *testing.T) {
	sock := fakeSocket(t,
		`{"WorkspacesChanged":{"workspaces":[{"id":1,"idx":1,"name":"PROJ-7","output":"eDP-1"}]}}`,
		`{"WindowsChanged":{"windows":[{"id":3,"title":"vim","app_id":"foot","pid":77,"workspace_id":1,"is_focused":true}]}}`,
	)
	s, err := At(sock).Events(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	tr := wm.NewTracker()
	for range 2 {
		u, err := s.Next()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := u(tr); err != nil {
			t.Fatal(err)
		}
	}
	if f := tr.Focused(); f == nil || f.PID != 77 || f.WorkspaceName != "PROJ-7" {
		t.Fatalf("focus %+v", f)
	}
}
