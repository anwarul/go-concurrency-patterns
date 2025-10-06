package entities

import "sync"

// SafeCounter is a thread-safe counter that uses mutex for synchronization.
type SafeCounter struct {
	mu    sync.Mutex // mu protects the count field from concurrent access
	count int        // count holds the current counter value
}

// Increment safely increments the counter by 1.
func (c *SafeCounter) Increment() {
	c.mu.Lock()
	c.count++
	c.mu.Unlock()
}

// Value safely returns the current counter value.
func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}
