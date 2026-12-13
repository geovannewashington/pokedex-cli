// package pokecache is responsible for all caching logic in our pokedex cli.
package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	mu      sync.Mutex
	entries map[string]cacheEntry // entries maps a cache key to it's data
}

type cacheEntry struct {
	createdAt time.Time // createdAt represents when the entry was created
	val       []byte    // val represents the raw data we're caching
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.entries[key] = cacheEntry{time.Now(), val} 
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if cache, exists := c.entries[key]; exists {
		return cache.val, true	
	}
	return nil, false
}

// readLoop reaps cache entries older than the interval 
func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval) 
	defer ticker.Stop()

	for range ticker.C {
		for key, entry := range c.entries {
			if time.Since(entry.createdAt) > interval {
				delete(c.entries, key)
			}
		}
	}
}

func NewCache(interval time.Duration) *Cache {
	var cache Cache
	cache.entries = make(map[string]cacheEntry)
	go cache.reapLoop(interval)
	
	return &cache
}
