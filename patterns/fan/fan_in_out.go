package fan

import (
	"fmt"
	"sync"
	"time"
)

func Example_FanOutFanIn() {
	fmt.Println("\n=== Fan-Out, Fan-In Pattern ===")

	// Input channel
	jobs := make(chan int, 20)

	// Fan-out: Start multiple workers
	const numWorkers = 3
	workers := make([]<-chan int, numWorkers)
	for i := 0; i < numWorkers; i++ {
		workers[i] = fanOutWorker(jobs)
	}

	// Send jobs
	go func() {
		for i := 1; i <= 10; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	// Fan-in: Merge results
	results := fanIn(workers...)

	// Collect results
	fmt.Println("Results:")
	for result := range results {
		fmt.Printf("%d ", result)
	}
	fmt.Println()
}

func fanOutWorker(jobs <-chan int) <-chan int {
	results := make(chan int)
	go func() {
		defer close(results)
		for job := range jobs {
			// Simulate work
			time.Sleep(100 * time.Millisecond)
			results <- job * job
		}
	}()
	return results
}

func fanIn(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	wg.Add(len(channels))
	for _, ch := range channels {
		go func(c <-chan int) {
			defer wg.Done()
			for n := range c {
				out <- n
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
