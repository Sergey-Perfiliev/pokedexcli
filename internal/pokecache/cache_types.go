package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	entries   map[string]cacheEntry
	interval  time.Duration
	mu        sync.Mutex
	done      chan struct{}
	stopped   chan struct{}
	closeOnce sync.Once
}
