package pokecache

import (
	"fmt"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = time.Second * 5
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "areas: 0",
			val: []byte("first 10 areas"),
		},
		{
			key: "areas: 10",
			val: []byte("second 10 areas"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := NewCache(interval)
			t.Cleanup(cache.Close)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find a key")
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value")
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	cache := NewCache(5 * time.Millisecond)
	t.Cleanup(cache.Close)
	cache.Add("areas: 0", []byte("testdata"))

	// Check the backing map: Get also removes expired entries on its own.
	deadline := time.After(time.Second)
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-deadline:
			t.Fatal("cleanup did not remove the expired entry")
		case <-ticker.C:
			cache.mu.Lock()
			_, found := cache.entries["areas: 0"]
			cache.mu.Unlock()
			if !found {
				return
			}
		}
	}
}

func TestGetRejectsExpiredEntryBeforeCleanup(t *testing.T) {
	cache := NewCache(time.Hour)
	t.Cleanup(cache.Close)
	cache.Add("pokemon", []byte("expired"))
	cache.mu.Lock()
	entry := cache.entries["pokemon"]
	entry.createdAt = time.Now().Add(-2 * time.Hour)
	cache.entries["pokemon"] = entry
	cache.mu.Unlock()

	if _, found := cache.Get("pokemon"); found {
		t.Fatal("Get returned expired data")
	}
}

func TestCloseStopsCleanup(t *testing.T) {
	cache := NewCache(time.Hour)
	cache.Close()
	cache.Close()
	select {
	case <-cache.stopped:
	default:
		t.Fatal("Close returned before cleanup stopped")
	}
}

func TestGetMissingKey(t *testing.T) {
	cache := NewCache(time.Minute)
	t.Cleanup(cache.Close)
	value, found := cache.Get("missing")
	if found || value != nil {
		t.Fatalf("missing key returned (%q, %v), want (nil, false)", value, found)
	}
}

func TestAddReplacesExistingValue(t *testing.T) {
	cache := NewCache(time.Minute)
	t.Cleanup(cache.Close)
	cache.Add("pokemon", []byte("old"))
	cache.Add("pokemon", []byte("new"))
	value, found := cache.Get("pokemon")
	if !found || string(value) != "new" {
		t.Fatalf("Get = (%q, %v), want (new, true)", value, found)
	}
}
