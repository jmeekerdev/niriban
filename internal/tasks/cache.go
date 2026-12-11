package tasks

import (
	"slices"
	"sync"
	"time"
)

// Cached lists a slow source at most once per TTL and keeps its last good list when a fetch fails.
type Cached struct {
	Source
	ttl time.Duration
	now func() time.Time

	mu      sync.Mutex
	items   []Item
	err     error
	fetched time.Time
}

// Cache wraps s so its listing is reused for ttl.
func Cache(s Source, ttl time.Duration, now func() time.Time) *Cached {
	return &Cached{Source: s, ttl: ttl, now: now}
}

func (c *Cached) Mine() ([]Item, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.fetched.IsZero() || c.now().Sub(c.fetched) > c.ttl {
		items, err := c.Source.Mine()
		c.fetched, c.err = c.now(), err
		if err == nil {
			c.items = slices.Clone(items)
		}
	}
	return slices.Clone(c.items), c.err
}

// Refresh makes the next Mine fetch.
func (c *Cached) Refresh() {
	c.mu.Lock()
	c.fetched = time.Time{}
	c.mu.Unlock()
}

// Finish finishes key and takes it off the cached list.
func (c *Cached) Finish(key string) (string, error) {
	status, err := c.Source.Finish(key)
	if err == nil {
		c.mu.Lock()
		c.items = slices.DeleteFunc(c.items, func(i Item) bool { return i.Key == key })
		c.mu.Unlock()
	}
	return status, err
}
