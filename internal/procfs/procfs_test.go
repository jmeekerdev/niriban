package procfs

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func fakeProc(t *testing.T, procs map[int][2]int) {
	t.Helper()
	root := t.TempDir()
	for pid, pu := range procs {
		dir := filepath.Join(root, fmt.Sprint(pid))
		os.MkdirAll(dir, 0o755)
		body := fmt.Sprintf("Name:\tx\nPPid:\t%d\nUid:\t%d\t%d\t%d\t%d\n", pu[0], pu[1], pu[1], pu[1], pu[1])
		os.WriteFile(filepath.Join(dir, "status"), []byte(body), 0o644)
	}
	old := Root
	Root = root
	t.Cleanup(func() { Root = old })
}

func TestAncestorsAndUID(t *testing.T) {
	// 500 (shell, uid 1001) <- 400 (sudo, uid 0) <- 300 (terminal, uid 1000) <- 1
	fakeProc(t, map[int][2]int{500: {400, 1001}, 400: {300, 0}, 300: {1, 1000}})
	if got := Ancestors(500, 10); fmt.Sprint(got) != "[400 300]" {
		t.Fatalf("ancestors %v", got)
	}
	if got := Ancestors(500, 1); len(got) != 1 {
		t.Fatalf("max ignored: %v", got)
	}
	if UID(500) != 1001 || UID(999) != -1 || UID(0) != -1 {
		t.Fatal("uid lookup")
	}
}

func TestRealProcSelf(t *testing.T) {
	if UID(os.Getpid()) != os.Getuid() {
		t.Fatal("own uid mismatch")
	}
	if a := Ancestors(os.Getpid(), 64); len(a) == 0 || a[0] != os.Getppid() {
		t.Fatalf("own ancestors %v", a)
	}
}
