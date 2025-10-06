package advance

import (
	"fmt"
	"time"
)

func Example_RateLimiting() {
	fmt.Println("\n=== Rate Limiting ===")

	requests := make(chan int, 10)
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)

	// Limit: 1 request per 200ms
	limiter := time.Tick(200 * time.Millisecond)

	for req := range requests {
		<-limiter // Wait for rate limiter
		fmt.Printf("Processing request %d at %v\n", req, time.Now().Format("15:04:05.000"))
	}
}
