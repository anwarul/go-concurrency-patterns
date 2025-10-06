package entities

import (
	"sync"
)

// Cache is a thread-safe key-value cache using read-write mutex.
// It allows multiple concurrent readers but exclusive writers.
type Cache struct {
	mu   sync.RWMutex      // mu protects the data map with read-write semantics
	data map[string]string // data stores the key-value pairs
}

// NewCache creates a new empty cache instance.
func NewCache() *Cache {
	return &Cache{
		data: make(map[string]string),
	}
}

// Get retrieves a value by key from the cache.
// It returns the value and a boolean indicating if the key was found.
func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock() // Multiple readers can proceed
	defer c.mu.RUnlock()
	val, ok := c.data[key]
	return val, ok
}

// Set stores or updates a key-value pair in the cache.
func (c *Cache) Set(key, value string) {
	c.mu.Lock() // Exclusive access for writes
	defer c.mu.Unlock()
	c.data[key] = value
}
