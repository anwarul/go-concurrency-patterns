package mutex

import (
	"fmt"
	"go-concurrency-patterns/internal/entities"
	"sync"
)

func Example_RaceCondition() {
	fmt.Println("\n=== Race Condition (Unsafe) ===")

	counter := &entities.UnsafeCounter{}
	var wg sync.WaitGroup

	// 100 goroutines incrementing 10 times each
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				counter.Increment()
			}
		}()
	}

	wg.Wait()
	fmt.Printf("Expected: 1000, Got: %d (likely less due to race)\n", counter.Value())
	fmt.Println("Run with: go run -race main.go to detect races")
}

func Example_SafeCounter() {
	fmt.Println("\n=== Safe Counter with Mutex ===")

	counter := &entities.SafeCounter{}
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				counter.Increment()
			}
		}()
	}

	wg.Wait()
	fmt.Printf("Expected: 1000, Got: %d (always correct)\n", counter.Value())
}

func Example_RWMutex() {
	fmt.Println("\n=== RWMutex Example ===")

	cache := entities.NewCache()
	var wg sync.WaitGroup

	// Writers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", id)
			cache.Set(key, fmt.Sprintf("value-%d", id))
			fmt.Printf("Written: %s\n", key)
		}(i)
	}

	// Readers
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", id%5)
			if val, ok := cache.Get(key); ok {
				fmt.Printf("Read %s: %s\n", key, val)
			}
		}(i)
	}

	wg.Wait()
}
