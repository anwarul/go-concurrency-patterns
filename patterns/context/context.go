package context

import (
	"context"
	"fmt"
	"time"
)

func Example_ContextCancellation() {
	fmt.Println("\n=== Context Cancellation ===")

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("Goroutine received cancellation signal")
				return
			default:
				fmt.Println("Working...")
				time.Sleep(300 * time.Millisecond)
			}
		}
	}()

	time.Sleep(1 * time.Second)
	fmt.Println("Cancelling context")
	cancel()
	time.Sleep(500 * time.Millisecond)
}
func Example_ContextTimeout() {
	fmt.Println("\n=== Context with Timeout ===")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	result := make(chan string)

	go func() {
		// Simulate long-running operation
		time.Sleep(3 * time.Second)
		result <- "operation completed"
	}()

	select {
	case res := <-result:
		fmt.Println(res)
	case <-ctx.Done():
		fmt.Printf("Operation cancelled: %v\n", ctx.Err())
	}
}

func Example_ContextDeadline() {
	fmt.Println("\n=== Context with Deadline ===")

	deadline := time.Now().Add(1 * time.Second)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	go performOperationWithContext(ctx)

	time.Sleep(2 * time.Second)
}

func performOperationWithContext(ctx context.Context) {
	select {
	case <-time.After(2 * time.Second):
		fmt.Println("Operation completed")
	case <-ctx.Done():
		fmt.Printf("Operation stopped: %v\n", ctx.Err())
	}
}
