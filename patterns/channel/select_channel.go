package channel

import (
	"fmt"
	"time"
)

func Example_BasicSelect() {
	fmt.Println("\n=== Basic Select ===")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(500 * time.Millisecond)
		ch1 <- "from channel 1"
	}()

	go func() {
		time.Sleep(300 * time.Millisecond)
		ch2 <- "from channel 2"
	}()

	// Select waits for first available channel
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("Received:", msg1)
		case msg2 := <-ch2:
			fmt.Println("Received:", msg2)
		}
	}
}

// Example 4.2: Select with timeout
func Example_SelectTimeout() {
	fmt.Println("\n=== Select with Timeout ===")

	result := make(chan string)

	go func() {
		time.Sleep(2 * time.Second)
		result <- "Operation completed"
	}()

	select {
	case res := <-result:
		fmt.Println(res)
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout! Operation took too long")
	}
}

// Example 4.3: Non-blocking operations
func Example_NonBlockingSelect() {
	fmt.Println("\n=== Non-blocking Select ===")

	messages := make(chan string)
	signals := make(chan bool)

	// Non-blocking receive
	select {
	case msg := <-messages:
		fmt.Println("Received:", msg)
	default:
		fmt.Println("No message available")
	}

	// Non-blocking send
	msg := "test message"
	select {
	case messages <- msg:
		fmt.Println("Message sent")
	default:
		fmt.Println("Cannot send, no receiver ready")
	}

	close(messages)
	close(signals)
}

// Example 4.4: Select with done channel
func Example_SelectDoneChannel() {
	fmt.Println("\n=== Select with Done Channel ===")

	done := make(chan bool)

	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				fmt.Println("Working...")
			case <-done:
				fmt.Println("Stopping worker")
				return
			}
		}
	}()

	time.Sleep(1 * time.Second)
	done <- true
	time.Sleep(200 * time.Millisecond)
}
