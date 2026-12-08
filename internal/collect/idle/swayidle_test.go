package idle

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestArgsQuoteSelfAndCoverIdleOnly(t *testing.T) {
	r := &Runner{Command: []string{"swayidle", "-w"}, Self: "/home/me/bin/nir'iban", Timeout: 2 * time.Minute}
	args := r.Args()
	if args[0] != "swayidle" || args[1] != "-w" || args[2] != "timeout" || args[3] != "120" {
		t.Fatalf("args prefix: %q", args[:4])
	}
	if args[4] != `'/home/me/bin/nir'\''iban' emit idle start --since-sec 120` {
		t.Fatalf("timeout cmd: %s", args[4])
	}
	if len(args) != 7 || args[5] != "resume" || !strings.HasSuffix(args[6], " emit idle end") {
		t.Fatalf("want only timeout and resume (logind covers lock and sleep): %q", args)
	}
	// The quoted command must survive sh -c intact.
	out, err := exec.Command("sh", "-c", "printf %s "+shellQuote("/a b/it's")).Output()
	if err != nil || string(out) != "/a b/it's" {
		t.Fatalf("quote round trip: %q %v", out, err)
	}
}
