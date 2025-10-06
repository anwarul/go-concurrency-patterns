// Package sync demonstrates synchronization patterns using Go's sync package,
// including WaitGroup for coordinating multiple goroutines.
package sync

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func Example_WaitGroup() {
	fmt.Println("\n=== WaitGroup Example ===")

	var wg sync.WaitGroup

	tasks := []string{"Database", "Cache", "API", "Queue"}

	for _, task := range tasks {
		wg.Add(1) // Increment counter before starting goroutine

		go func(taskName string) {
			defer wg.Done() // Decrement counter when done

			fmt.Printf("Initializing %s...\n", taskName)
			time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
			fmt.Printf("%s initialized\n", taskName)
		}(task)
	}

	fmt.Println("Waiting for all tasks to complete...")
	wg.Wait() // Block until counter reaches 0
	fmt.Println("All tasks completed!")
}

// Example 2.2: WaitGroup with error collection
func Example_WaitGroupWithErrors() {
	fmt.Println("\n=== WaitGroup with Error Handling ===")

	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		errors []error
	)

	services := []string{"payment", "notification", "analytics"}

	for _, service := range services {
		wg.Add(1)

		go func(svc string) {
			defer wg.Done()

			if err := initializeService(svc); err != nil {
				mu.Lock()
				errors = append(errors, fmt.Errorf("failed to init %s: %w", svc, err))
				mu.Unlock()
			}
		}(service)
	}

	wg.Wait()

	if len(errors) > 0 {
		fmt.Println("Errors occurred during initialization:")
		for _, err := range errors {
			fmt.Printf("  - %v\n", err)
		}
	} else {
		fmt.Println("All services initialized successfully")
	}
}

func initializeService(name string) error {
	time.Sleep(200 * time.Millisecond)
	if name == "analytics" {
		return fmt.Errorf("connection timeout")
	}
	fmt.Printf("Service %s started\n", name)
	return nil
}
