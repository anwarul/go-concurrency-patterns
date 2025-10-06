package channel

import (
	"fmt"
	"time"
)

func Example_UnbufferedChannel() {
	fmt.Println("\n=== Unbuffered Channel ===")

	messages := make(chan string)

	// Sender goroutine
	go func() {
		fmt.Println("Sending message...")
		messages <- "Hello, Channel!" // Blocks until receiver is ready
		fmt.Println("Message sent")
	}()

	// Give sender time to start
	time.Sleep(100 * time.Millisecond)

	// Receiver
	fmt.Println("Receiving message...")
	msg := <-messages // Blocks until message arrives
	fmt.Printf("Received: %s\n", msg)
}
