package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"

	"github.com/jmeekerdev/niriban/internal/config"
)

func runState(args []string) error {
	fs := flag.NewFlagSet("state", flag.ExitOnError)
	once := fs.Bool("once", false, "print the current state and exit")
	fs.Parse(args)
	sock := config.DefaultPaths().StateSocket()
	conn, err := net.Dial("unix", sock)
	if err != nil {
		return fmt.Errorf("daemon not reachable at %s: %w", sock, err)
	}
	defer conn.Close()
	return copyState(conn, os.Stdout, *once)
}

// copyState relays state lines as they arrive, flushing each so pipes see it at once.
func copyState(r io.Reader, w io.Writer, once bool) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for sc.Scan() {
		if _, err := fmt.Fprintf(w, "%s\n", sc.Bytes()); err != nil {
			return err
		}
		if once {
			return nil
		}
	}
	return sc.Err()
}
