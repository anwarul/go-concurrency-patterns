package advance

import (
	"fmt"
	"time"
)

func Example_GracefulShutdown() {
	fmt.Println("\n=== Graceful Shutdown ===")

	done := make(chan bool)
	quit := make(chan bool)

	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				fmt.Println("Tick")
			case <-quit:
				fmt.Println("Received quit signal, cleaning up...")
				time.Sleep(500 * time.Millisecond)
				fmt.Println("Cleanup complete")
				done <- true
				return
			}
		}
	}()

	time.Sleep(1 * time.Second)
	quit <- true
	<-done
	fmt.Println("Shutdown complete")
}
