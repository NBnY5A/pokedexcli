package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	mu      sync.RWMutex
	content map[string]cacheEntry
}

type cacheEntry struct {
	createdAt time.Time
	value     []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{content: make(map[string]cacheEntry)}
	go cache.reapLoop(interval)
	return cache
}

func (c *Cache) AddKey(key string, val []byte) {
	defer c.mu.Unlock()
	c.mu.Lock()
	c.content[key] = cacheEntry{
		createdAt: time.Now(),
		value:     val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	defer c.mu.Unlock()
	c.mu.Lock()
	content, ok := c.content[key]
	if !ok {
		return nil, false
	}

	return content.value, ok
}

// Delete values of map passed an interval
func (c *Cache) reapLoop(interval time.Duration) {
	ch := time.Tick(interval)
	for range ch {
		c.mu.Lock()
		for k, v := range c.content {
			if time.Since(v.createdAt) > interval {
				delete(c.content, k)
			}
		}
		c.mu.Unlock()
	}
}
