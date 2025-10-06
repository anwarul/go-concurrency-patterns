package request

import (
	"context"
	"fmt"
	"time"
)

func Example_HTTPRequestSimulation() {
	fmt.Println("\n=== HTTP Request Simulation ===")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	result := make(chan string, 1)
	errors := make(chan error, 1)

	go func() {
		// Simulate HTTP request
		time.Sleep(3 * time.Second)
		result <- "Response data"
	}()

	select {
	case res := <-result:
		fmt.Println("Success:", res)
	case err := <-errors:
		fmt.Println("Error:", err)
	case <-ctx.Done():
		fmt.Println("Request timeout")
	}
}
