package entities

import (
	"sync"
	"testing"
)

// Example test demonstrating how to test concurrent code
func TestSafeCounter_Concurrent(t *testing.T) {
	counter := &SafeCounter{}
	const numGoroutines = 100
	const incrementsPerGoroutine = 100

	var wg sync.WaitGroup

	// Start multiple goroutines incrementing the counter
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsPerGoroutine; j++ {
				counter.Increment()
			}
		}()
	}

	wg.Wait()

	expected := numGoroutines * incrementsPerGoroutine
	if got := counter.Value(); got != expected {
		t.Errorf("SafeCounter.Value() = %v, want %v", got, expected)
	}
}

func TestConnectionPool(t *testing.T) {
	pool := NewConnectionPool(3)

	// Acquire all connections
	conn1 := pool.Acquire()
	conn2 := pool.Acquire()
	conn3 := pool.Acquire()

	if conn1 == nil || conn2 == nil || conn3 == nil {
		t.Error("Failed to acquire connections from pool")
	}

	// Release connections back
	pool.Release(conn1)
	pool.Release(conn2)
	pool.Release(conn3)

	// Should be able to acquire again
	conn4 := pool.Acquire()
	if conn4 == nil {
		t.Error("Failed to acquire connection after release")
	}
}

func BenchmarkSafeCounter(b *testing.B) {
	counter := &SafeCounter{}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			counter.Increment()
		}
	})
}
