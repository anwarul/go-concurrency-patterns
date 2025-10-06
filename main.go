// Package main demonstrates various Go concurrency patterns.
// This is the entry point that runs specific pattern examples.
package main

import (
	"flag"
	"fmt"
	"os"

	// Import all pattern packages
	"go-concurrency-patterns/internal/entities"
	"go-concurrency-patterns/patterns/advance"
	"go-concurrency-patterns/patterns/basic"
	"go-concurrency-patterns/patterns/channel"
	"go-concurrency-patterns/patterns/context"
	"go-concurrency-patterns/patterns/fan"
	"go-concurrency-patterns/patterns/mutex"
	"go-concurrency-patterns/patterns/pipeline"
	"go-concurrency-patterns/patterns/pool"
	"go-concurrency-patterns/patterns/sync"
	"go-concurrency-patterns/request"
)

func main() {
	var pattern = flag.String("pattern", "", "Specify which pattern to run (basic, channel, mutex, pool, etc.)")
	var all = flag.Bool("all", false, "Run all patterns")
	var help = flag.Bool("help", false, "Show help information")
	flag.Parse()

	fmt.Println("🚀 Go Concurrency Patterns Demo")
	fmt.Println("=================================")

	if *help {
		showAvailablePatterns()
		return
	}

	if *all {
		runAllPatterns()
		return
	}

	if *pattern == "" {
		showAvailablePatterns()
		return
	}

	switch *pattern {
	case "basic":
		runBasicPatterns()
	case "channel":
		runChannelPatterns()
	case "mutex":
		runMutexPatterns()
	case "pool":
		runPoolPatterns()
	case "pipeline":
		runPipelinePatterns()
	case "sync":
		runSyncPatterns()
	case "context":
		runContextPatterns()
	case "fan":
		runFanPatterns()
	case "advance":
		runAdvancePatterns()
	case "entities":
		runEntityPatterns()
	case "request":
		runRequestPatterns()
	default:
		fmt.Printf("Unknown pattern: %s\n", *pattern)
		showAvailablePatterns()
		os.Exit(1)
	}
}

func showAvailablePatterns() {
	fmt.Println("\nAvailable patterns:")
	fmt.Println("  basic     - Basic goroutine concepts")
	fmt.Println("  channel   - Channel communication patterns")
	fmt.Println("  mutex     - Mutex and synchronization")
	fmt.Println("  pool      - Worker pool patterns")
	fmt.Println("  pipeline  - Pipeline processing patterns")
	fmt.Println("  sync      - Sync package patterns (WaitGroup)")
	fmt.Println("  context   - Context patterns (cancellation, timeout)")
	fmt.Println("  fan       - Fan-in and fan-out patterns")
	fmt.Println("  advance   - Advanced patterns (error groups, rate limiting)")
	fmt.Println("  entities  - Entity examples (connection pool, cache)")
	fmt.Println("  request   - HTTP request patterns")
	fmt.Println("\nUsage:")
	fmt.Println("  go run main.go -pattern=basic")
	fmt.Println("  go run main.go -pattern=channel")
	fmt.Println("  go run main.go -all                    # Run all patterns")
	fmt.Println("  go run main.go -help                   # Show this help")
	fmt.Println("\nBuild and run:")
	fmt.Println("  go build && ./go-concurrency-patterns -pattern=basic")
	fmt.Println("\nOr run individual pattern files directly:")
	fmt.Println("  go run patterns/basic/basic_goroutine.go")
}

// runAllPatterns executes all available patterns
func runAllPatterns() {
	fmt.Println("Running all concurrency patterns...")
	fmt.Println()

	runBasicPatterns()
	runChannelPatterns()
	runMutexPatterns()
	runSyncPatterns()
	runContextPatterns()
	runPoolPatterns()
	runPipelinePatterns()
	runFanPatterns()
	runAdvancePatterns()
	runEntityPatterns()
	runRequestPatterns()

	fmt.Println("\n✅ All patterns completed!")
}

// runBasicPatterns executes basic goroutine patterns
func runBasicPatterns() {
	fmt.Println("📍 Running Basic Goroutine Patterns")
	fmt.Println("===================================")

	basic.Example_BasicGoroutine()
	basic.Example_AnonymousGoroutine()
	basic.Example_LoopVariableCapture()
}

// runChannelPatterns executes channel communication patterns
func runChannelPatterns() {
	fmt.Println("\n📍 Running Channel Patterns")
	fmt.Println("============================")

	channel.Example_UnbufferedChannel()
	channel.Example_BufferedChannel()
	channel.Example_ChannelDirections()
	channel.Example_ClosingChannels()
	channel.Example_BasicSelect()
	channel.Example_SelectTimeout()
	channel.Example_NonBlockingSelect()
	channel.Example_SelectDoneChannel()
}

// runMutexPatterns executes mutex and synchronization patterns
func runMutexPatterns() {
	fmt.Println("\n📍 Running Mutex Patterns")
	fmt.Println("==========================")

	mutex.Example_RaceCondition()
	mutex.Example_SafeCounter()
	mutex.Example_RWMutex()
}

// runSyncPatterns executes sync package patterns
func runSyncPatterns() {
	fmt.Println("\n📍 Running Sync Patterns")
	fmt.Println("=========================")

	sync.Example_WaitGroup()
	sync.Example_WaitGroupWithErrors()
}

// runContextPatterns executes context patterns
func runContextPatterns() {
	fmt.Println("\n📍 Running Context Patterns")
	fmt.Println("============================")

	context.Example_ContextCancellation()
	context.Example_ContextTimeout()
	context.Example_ContextDeadline()
}

// runPoolPatterns executes worker pool patterns
func runPoolPatterns() {
	fmt.Println("\n📍 Running Pool Patterns")
	fmt.Println("=========================")

	pool.Example_WorkerPool()
}

// runPipelinePatterns executes pipeline patterns
func runPipelinePatterns() {
	fmt.Println("\n📍 Running Pipeline Patterns")
	fmt.Println("=============================")

	pipeline.Example_PipelineWithErrors()
}

// runFanPatterns executes fan-in and fan-out patterns
func runFanPatterns() {
	fmt.Println("\n📍 Running Fan Patterns")
	fmt.Println("========================")

	fan.Example_FanOutFanIn()
}

// runAdvancePatterns executes advanced concurrency patterns
func runAdvancePatterns() {
	fmt.Println("\n📍 Running Advanced Patterns")
	fmt.Println("=============================")

	advance.Example_ErrorGroup()
	advance.Example_RateLimiting()
	advance.Example_Semaphore()
	advance.Example_GracefulShutdown()
}

// runEntityPatterns executes entity examples
func runEntityPatterns() {
	fmt.Println("\n📍 Running Entity Patterns")
	fmt.Println("===========================")

	entities.Example_ConnectionPool()
}

// runRequestPatterns executes HTTP request patterns
func runRequestPatterns() {
	fmt.Println("\n📍 Running Request Patterns")
	fmt.Println("============================")

	request.Example_HTTPRequestSimulation()
}
