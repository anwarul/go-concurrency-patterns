package channel

import (
	"fmt"
	"time"
)

func Example_ChannelDirections() {
	fmt.Println("\n=== Channel Directions ===")

	messages := make(chan string)

	go producer(messages) // Can only send
	consumer(messages)    // Can only receive
}

// Producer can only send to channel
func producer(ch chan<- string) {
	messages := []string{"alpha", "beta", "gamma"}
	for _, msg := range messages {
		ch <- msg
		time.Sleep(100 * time.Millisecond)
	}
	close(ch)
}

// Consumer can only receive from channel
func consumer(ch <-chan string) {
	for msg := range ch {
		fmt.Printf("Consumed: %s\n", msg)
	}
}
