package pokecache

import "time"

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		entries:  make(map[string]CacheEntry),
		interval: interval,
	}
	go c.ReapLoop()
	return c
}
