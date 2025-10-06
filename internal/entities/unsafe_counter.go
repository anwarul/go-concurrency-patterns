package entities

// UnsafeCounter is a counter without any synchronization mechanism.
// This demonstrates race conditions in concurrent environments.
type UnsafeCounter struct {
	count int // count holds the current counter value (not protected!)
}

// Increment increments the counter by 1.
// WARNING: This is not thread-safe and will cause race conditions.
func (c *UnsafeCounter) Increment() {
	c.count++ // Race condition!
}

// Value returns the current counter value.
// WARNING: This is not thread-safe and may return inconsistent results.
func (c *UnsafeCounter) Value() int {
	return c.count // Race condition!
}
