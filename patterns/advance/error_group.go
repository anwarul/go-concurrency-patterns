// Package advance demonstrates advanced concurrency patterns including
// error groups, rate limiting, semaphores, and graceful shutdown techniques.
package advance

import (
	"fmt"
	"sync"
	"time"
)

func Example_ErrorGroup() {
	fmt.Println("\n=== Error Group Pattern ===")

	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		errors []error
	)

	tasks := []func() error{
		func() error { time.Sleep(100 * time.Millisecond); return nil },
		func() error { time.Sleep(200 * time.Millisecond); return fmt.Errorf("task 2 failed") },
		func() error { time.Sleep(150 * time.Millisecond); return nil },
	}

	for i, task := range tasks {
		wg.Add(1)
		go func(id int, t func() error) {
			defer wg.Done()

			if err := t(); err != nil {
				mu.Lock()
				errors = append(errors, fmt.Errorf("task %d: %w", id+1, err))
				mu.Unlock()
			}
		}(i, task)
	}

	wg.Wait()

	if len(errors) > 0 {
		fmt.Println("Errors occurred:")
		for _, err := range errors {
			fmt.Printf("  - %v\n", err)
		}
	} else {
		fmt.Println("All tasks completed successfully")
	}
}
