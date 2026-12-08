package attrib

import "sync"

// memo caches a pure lookup; it starts over when full so memory stays bounded.
type memo[K comparable] struct {
	mu  sync.Mutex
	max int
	m   map[K]string
	f   func(K) string
}

func newMemo[K comparable](max int, f func(K) string) *memo[K] {
	return &memo[K]{max: max, m: map[K]string{}, f: f}
}

func (c *memo[K]) get(k K) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.m[k]; ok {
		return v
	}
	if len(c.m) >= c.max {
		clear(c.m)
	}
	v := c.f(k)
	c.m[k] = v
	return v
}
