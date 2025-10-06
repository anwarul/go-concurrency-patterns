// Package channel demonstrates various channel patterns and techniques
// for goroutine communication in Go concurrency.
package channel

import "fmt"

func Example_BufferedChannel() {
	fmt.Println("\n=== Buffered Channel ===")

	// Channel with buffer of 3
	messages := make(chan string, 3)

	// Can send 3 messages without blocking
	messages <- "Message 1"
	messages <- "Message 2"
	messages <- "Message 3"
	fmt.Println("Sent 3 messages (no blocking)")

	// Receive all messages
	fmt.Println(<-messages)
	fmt.Println(<-messages)
	fmt.Println(<-messages)
}
