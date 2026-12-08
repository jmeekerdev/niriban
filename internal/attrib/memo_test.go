package attrib

import "testing"

func TestMemoCallsOncePerKeyAndBoundsSize(t *testing.T) {
	calls := 0
	m := newMemo(2, func(k int) string { calls++; return string(rune('a' + k)) })
	if m.get(0) != "a" || m.get(0) != "a" || calls != 1 {
		t.Fatalf("calls %d", calls)
	}
	m.get(1)
	m.get(2) // full: cache resets
	if len(m.m) > 2 {
		t.Fatalf("cache grew to %d", len(m.m))
	}
}

func TestOtherUserLooksUpOnce(t *testing.T) {
	o := opts(t, nil)
	n := 0
	o.UserName = func(int) string { n++; return "ai" }
	o.otherUser(1001)
	if o.otherUser(1001) != "ai" || n != 1 {
		t.Fatalf("lookups %d", n)
	}
}
