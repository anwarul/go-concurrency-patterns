package channel

import "fmt"

func Example_ClosingChannels() {
	fmt.Println("\n=== Closing Channels ===")

	numbers := make(chan int)

	// Producer
	go func() {
		for i := 1; i <= 5; i++ {
			numbers <- i
		}
		close(numbers) // Signal no more values
	}()

	// Consumer - range automatically stops when channel closes
	for num := range numbers {
		fmt.Printf("Processing: %d\n", num)
	}

	// Checking if channel is closed
	val, ok := <-numbers
	if !ok {
		fmt.Println("Channel is closed")
	} else {
		fmt.Printf("Received: %d\n", val)
	}
}
