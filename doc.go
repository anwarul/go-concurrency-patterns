/*
Package go-concurrency-patterns provides a comprehensive collection of
Go concurrency patterns and examples.

This package demonstrates various concurrency patterns including:

  - Basic goroutine concepts and patterns
  - Channel communication and synchronization
  - Worker pools and job processing
  - Pipeline processing patterns
  - Advanced patterns like rate limiting and error groups

Structure:

	internal/entities/  - Common data structures and types
	patterns/basic/     - Basic goroutine and concurrency concepts
	patterns/channel/   - Channel communication patterns
	patterns/mutex/     - Mutex and synchronization patterns
	patterns/pool/      - Worker pool patterns
	patterns/pipeline/  - Pipeline processing patterns
	patterns/advance/   - Advanced concurrency patterns

Usage:

	// Run the main demo program
	go run main.go -pattern=basic

	// Or run individual examples
	go run patterns/basic/basic_goroutine.go

	// Run tests with race detection
	go test -race ./...

Best Practices Demonstrated:

  - Use channels for communication, mutexes for protecting shared state
  - Always handle goroutine lifecycle to avoid leaks
  - Use context for cancellation and timeout management
  - Test concurrent code with race detection enabled
*/
package main
