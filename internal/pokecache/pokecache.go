package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	mu sync.Mutex
	entries map[string]cacheEntry
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val []byte  
}

func NewCache(interval time.Duration) *Cache {
	var new_cache Cache 
	new_cache.entries = make(map[string]cacheEntry)
	new_cache.interval = interval

	go new_cache.reapLoop()
	
	return &new_cache
}

// reapLoop()
func (c *Cache) reapLoop() {
	// creater a ticker
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		// this block runs every c.interval
		c.mu.Lock()
		for key, eachEntry := range c.entries {
			if time.Since(eachEntry.createdAt) > c.interval {
				delete(c.entries, key)
			}
		}
		c.mu.Unlock()
	}
}

// struct methods
// Add method
func (c *Cache) Add(key string, val []byte) {
	new_entry := cacheEntry{
		createdAt: time.Now(),
		val: val,
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = new_entry
}

// Get method
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	return entry.val , true
}

