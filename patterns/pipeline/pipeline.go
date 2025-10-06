package pipeline

import (
	"context"
	"fmt"
	"go-concurrency-patterns/internal/entities"
	"time"
)

func Example_PipelineWithErrors() {
	fmt.Println("\n=== Pipeline with Error Handling ===")

	input := []int{1, 2, 3, 4, 5}

	// Stage 1: Generate with context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	generated := generateWithContext(ctx, input)
	processed := processWithErrors(ctx, generated)

	// Collect results
	for result := range processed {
		if result.Error != nil {
			fmt.Printf("Error: %v\n", result.Error)
		} else {
			fmt.Printf("Result: %d\n", result.Value)
		}
	}
}

func generateWithContext(ctx context.Context, nums []int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func processWithErrors(ctx context.Context, in <-chan int) <-chan entities.PipelineResult {
	out := make(chan entities.PipelineResult)
	go func() {
		defer close(out)
		for n := range in {
			// Simulate processing with potential error
			var result entities.PipelineResult
			if n%2 == 0 {
				result = entities.PipelineResult{Value: n * n, Error: nil}
			} else {
				result = entities.PipelineResult{Value: 0, Error: fmt.Errorf("odd number: %d", n)}
			}

			select {
			case out <- result:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
