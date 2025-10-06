package advance

import (
	"fmt"
	"sync"
	"time"
)

func Example_Semaphore() {
	fmt.Println("\n=== Semaphore Pattern ===")

	const maxConcurrent = 3
	sem := make(chan struct{}, maxConcurrent)

	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			fmt.Printf("Goroutine %d acquired semaphore\n", id)

			// Do work
			time.Sleep(500 * time.Millisecond)
			fmt.Printf("Goroutine %d releasing semaphore\n", id)

			// Release semaphore
			<-sem
		}(i)
	}

	wg.Wait()
	fmt.Println("All goroutines completed")
}
