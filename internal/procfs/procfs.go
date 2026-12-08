// Package procfs reads process owner and parent information from /proc.
package procfs

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Root is the procfs mount; tests point it at a fixture tree.
var Root = "/proc"

// Status holds the fields niriban needs from /proc/<pid>/status.
type Status struct {
	PPid int
	UID  int
}

// ReadStatus parses /proc/<pid>/status.
func ReadStatus(pid int) (Status, error) {
	f, err := os.Open(filepath.Join(Root, strconv.Itoa(pid), "status"))
	if err != nil {
		return Status{}, err
	}
	defer f.Close()
	st := Status{PPid: -1, UID: -1}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, val, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		fields := strings.Fields(val)
		if len(fields) == 0 {
			continue
		}
		switch key {
		case "PPid":
			st.PPid, _ = strconv.Atoi(fields[0])
		case "Uid":
			st.UID, _ = strconv.Atoi(fields[0])
		}
	}
	if st.PPid < 0 || st.UID < 0 {
		return st, fmt.Errorf("pid %d: incomplete status", pid)
	}
	return st, sc.Err()
}

// UID returns the real UID owning pid, or -1 if unknown.
func UID(pid int) int {
	if pid <= 0 {
		return -1
	}
	st, err := ReadStatus(pid)
	if err != nil {
		return -1
	}
	return st.UID
}

// Ancestors returns the parent chain of pid (nearest first), stopping at init or after max entries.
// Processes of other users stay visible in /proc, so the chain crosses sudo boundaries.
func Ancestors(pid, max int) []int {
	var out []int
	for len(out) < max {
		st, err := ReadStatus(pid)
		if err != nil || st.PPid <= 1 {
			break
		}
		out = append(out, st.PPid)
		pid = st.PPid
	}
	return out
}
