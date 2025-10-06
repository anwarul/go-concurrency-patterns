// Package pool demonstrates worker pool patterns for managing
// concurrent job processing with a fixed number of workers.
package pool

import (
	"fmt"
	"go-concurrency-patterns/internal/entities"
	"math/rand"
	"sync"
	"time"
)

// Example_WorkerPool demonstrates a basic worker pool pattern.
// It creates a fixed number of workers to process jobs concurrently.
func Example_WorkerPool() {
	fmt.Println("\n=== Worker Pool Pattern ===")

	const numWorkers = 3
	const numJobs = 10

	jobs := make(chan entities.Job, numJobs)
	results := make(chan entities.Result, numJobs)

	// Start workers
	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	// Send jobs
	go func() {
		for j := 1; j <= numJobs; j++ {
			jobs <- entities.Job{ID: j, Data: fmt.Sprintf("task-%d", j)}
		}
		close(jobs)
	}()

	// Close results when all workers done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	for result := range results {
		if result.Error != nil {
			fmt.Printf("Job %d failed: %v\n", result.JobID, result.Error)
		} else {
			fmt.Printf("Job %d completed: %s\n", result.JobID, result.Output)
		}
	}
}

func worker(id int, jobs <-chan entities.Job, results chan<- entities.Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Printf("Worker %d started job %d\n", id, job.ID)

		// Simulate work
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)

		// Simulate occasional failure
		var err error
		if rand.Float32() < 0.2 {
			err = fmt.Errorf("processing error")
		}

		results <- entities.Result{
			JobID:  job.ID,
			Output: fmt.Sprintf("processed-%s", job.Data),
			Error:  err,
		}

		fmt.Printf("Worker %d finished job %d\n", id, job.ID)
	}
}
