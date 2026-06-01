package commons

import (
	"sync"
	"time"
)

type CacheEntry struct {
	data        interface{}
	lastUpdated time.Time
}

type Cache struct {
	entries  map[string]CacheEntry
	mutex    sync.RWMutex
	lifetime time.Duration
}

func NewCache(lifetime time.Duration) *Cache {
	return &Cache{
		entries:  make(map[string]CacheEntry),
		lifetime: lifetime,
	}
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	entry, exists := c.entries[key]
	if !exists {
		return nil, false
	}

	if time.Since(entry.lastUpdated) > c.lifetime {
		return nil, false
	}

	return entry.data, true
}

func (c *Cache) Set(key string, data interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.entries[key] = CacheEntry{
		data:        data,
		lastUpdated: time.Now(),
	}
}
