// Package basic demonstrates fundamental goroutine concepts and basic
// concurrent programming patterns in Go.
package basic

import (
	"fmt"
	"time"
)

func Example_BasicGoroutine() {
	fmt.Println("Go Concurrency Patterns - Comprehensive Examples")
	fmt.Println("Repository: https://github.com/anwarul/go-concurrency-patterns")
	fmt.Println("=" + string(make([]byte, 70)))

	// Sequential execution
	fmt.Println("Starting sequential tasks...")
	performTask("Task-1")
	performTask("Task-2")

	fmt.Println("\nStarting concurrent tasks...")
	// Concurrent execution
	go performTask("Goroutine-1")
	go performTask("Goroutine-2")
	go performTask("Goroutine-3")

	// BAD: Using sleep to wait
	// This is just for demonstration
	time.Sleep(2 * time.Second)
	fmt.Println("Basic goroutine example completed")
}

// Example 1.2: Goroutine with anonymous function
func Example_AnonymousGoroutine() {
	fmt.Println("\n=== Anonymous Goroutine ===")

	message := "Hello from anonymous goroutine"

	// Anonymous function as goroutine
	go func() {
		fmt.Println(message)
	}()

	// With parameters (safer - avoids closure issues)
	go func(msg string) {
		fmt.Printf("Message: %s\n", msg)
	}(message)

	time.Sleep(500 * time.Millisecond)
}

// Example 1.3: Common pitfall - loop variable capture
func Example_LoopVariableCapture() {
	fmt.Println("\n=== Loop Variable Capture ===")

	// WRONG: All goroutines see the same variable
	fmt.Println("Wrong way:")
	for i := 0; i < 3; i++ {
		go func() {
			fmt.Printf("Value: %d\n", i) // May print 3, 3, 3
		}()
	}
	time.Sleep(100 * time.Millisecond)

	// CORRECT: Pass as parameter
	fmt.Println("Correct way:")
	for i := 0; i < 3; i++ {
		go func(val int) {
			fmt.Printf("Value: %d\n", val) // Prints 0, 1, 2
		}(i)
	}
	time.Sleep(100 * time.Millisecond)
}

func performTask(name string) {
	for i := 0; i < 3; i++ {
		fmt.Printf("[%s] Working... step %d\n", name, i+1)
		time.Sleep(300 * time.Millisecond)
	}
}
