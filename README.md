# Go Concurrency Patterns

A comprehensive collection of Go concurrency patterns and examples demonstrating the power and elegance of Go's concurrent programming model.

## Project Structure

```
go-concurrency-patterns/
├── internal/
│   └── entities/          # Common data structures and types
│       ├── cache.go       # Thread-safe cache with RWMutex
│       ├── connection_pool.go # Connection pool implementation
│       ├── job.go         # Job definition for worker patterns
│       ├── result.go      # Result types for pipeline/worker patterns
│       ├── safe_counter.go   # Thread-safe counter with mutex
│       └── unsafe_counter.go # Unsafe counter (demonstrates race conditions)
├── patterns/
│   ├── basic/             # Basic goroutine concepts
│   ├── channel/           # Channel communication patterns
│   ├── context/           # Context-based patterns
│   ├── fan/              # Fan-in and fan-out patterns
│   ├── mutex/            # Mutex and synchronization patterns
│   ├── pipeline/         # Pipeline processing patterns
│   ├── pool/             # Worker pool patterns
│   ├── sync/             # sync package patterns (WaitGroup, etc.)
│   └── advance/          # Advanced patterns (error groups, rate limiting, etc.)
├── request/              # HTTP request patterns
└── main.go              # Entry point
```

## Patterns Covered

### Basic Patterns
- **Goroutines**: Basic goroutine creation and execution
- **Channels**: Buffered/unbuffered channels, directional channels, select statements

### Synchronization Patterns
- **Mutex**: Read-write mutexes, safe vs unsafe operations
- **WaitGroup**: Coordinating multiple goroutines
- **Context**: Cancellation and timeout patterns

### Advanced Patterns
- **Worker Pools**: Fixed-size worker pools for job processing
- **Pipeline**: Multi-stage data processing pipelines
- **Fan-in/Fan-out**: Distributing and collecting work
- **Rate Limiting**: Controlling request/operation rates
- **Error Groups**: Coordinated error handling across goroutines
- **Graceful Shutdown**: Clean application termination

## Running Examples

```bash
# Clone the repository
git clone <repository-url>
cd go-concurrency-patterns

# Build the project
go build

# Run the main program
./go-concurrency-patterns

# Or run specific pattern examples directly
go run patterns/basic/basic_goroutine.go
go run patterns/channel/buffered_channel.go
```

## Key Concepts Demonstrated

- **Goroutines**: Lightweight threads managed by Go runtime
- **Channels**: Type-safe communication between goroutines
- **Select**: Non-blocking channel operations
- **Mutexes**: Protecting shared data from race conditions
- **Context**: Cancellation and deadline management
- **Patterns**: Proven solutions to common concurrency problems

## Best Practices

- Use channels for communication, mutexes for protecting shared state
- Always handle goroutine lifecycle and avoid goroutine leaks
- Use context for cancellation and timeout management
- Prefer composition over complex inheritance in concurrent designs
- Test concurrent code thoroughly with race detection enabled

## Testing

```bash
# Run tests with race detection
go test -race ./...

# Build with race detection
go build -race
```