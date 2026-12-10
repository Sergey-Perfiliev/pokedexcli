package pokecache

import "time"

func NewCache(interval time.Duration) *Cache {
	if interval <= 0 {
		panic("cache interval must be positive")
	}
	c := &Cache{
		entries:  make(map[string]cacheEntry),
		interval: interval,
		done:     make(chan struct{}),
		stopped:  make(chan struct{}),
	}
	go c.reapLoop()
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{createdAt: time.Now(), val: val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	// Expired data must not be returned between cleanup ticks.
	if time.Since(entry.createdAt) >= c.interval {
		delete(c.entries, key)
		return nil, false
	}
	return entry.val, true
}

// Close stops the cleanup goroutine. Calling Close more than once is safe.
func (c *Cache) Close() {
	c.closeOnce.Do(func() { close(c.done) })
	<-c.stopped
}

func (c *Cache) reapLoop() {
	defer close(c.stopped)
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-c.done:
			return
		case now := <-ticker.C:
			c.mu.Lock()
			for key, entry := range c.entries {
				if now.Sub(entry.createdAt) >= c.interval {
					delete(c.entries, key)
				}
			}
			c.mu.Unlock()
		}
	}
}
