# Contributing to Go Concurrency Patterns

Thank you for your interest in contributing to this project! 🎉 This repository serves as a learning resource for Go concurrency patterns, and we welcome contributions from developers of all skill levels.

## Table of Contents

- [Getting Started](#getting-started)
- [How to Contribute](#how-to-contribute)
- [Development Setup](#development-setup)
- [Contributing Guidelines](#contributing-guidelines)
- [Code Style](#code-style)
- [Adding New Patterns](#adding-new-patterns)
- [Testing](#testing)
- [Documentation](#documentation)
- [Pull Request Process](#pull-request-process)
- [Community Guidelines](#community-guidelines)

## Getting Started

### Prerequisites

- Go 1.21 or higher
- Git
- A GitHub account

### Quick Setup

1. **Fork the repository**
   ```bash
   # Click the "Fork" button on GitHub, then clone your fork
   git clone https://github.com/YOUR_USERNAME/go-concurrency-patterns.git
   cd go-concurrency-patterns
   ```

2. **Set up the original repo as upstream**
   ```bash
   git remote add upstream https://github.com/anwarul/go-concurrency-patterns.git
   ```

3. **Install dependencies and test**
   ```bash
   go mod tidy
   go build
   go test ./...
   ```

4. **Run the examples**
   ```bash
   ./go-concurrency-patterns -help
   ./go-concurrency-patterns -pattern=basic
   ```

## How to Contribute

We welcome several types of contributions:

### 🐛 Bug Reports
Found a bug? Please [open an issue](https://github.com/anwarul/go-concurrency-patterns/issues) with:
- Clear description of the problem
- Steps to reproduce
- Expected vs actual behavior
- Go version and OS

### 💡 Feature Requests
Have an idea for a new concurrency pattern? [Open an issue](https://github.com/anwarul/go-concurrency-patterns/issues) with:
- Description of the pattern
- Why it would be valuable
- Example use cases
- Any reference materials

### 📚 Documentation Improvements
- Fix typos or unclear explanations
- Add more detailed comments
- Improve README or other docs
- Add better examples

### 🔧 Code Contributions
- Fix bugs
- Add new concurrency patterns
- Improve existing examples
- Performance optimizations
- Better error handling

## Development Setup

### Branch Strategy

1. **Create a feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   # or
   git checkout -b fix/issue-description
   ```

2. **Keep your branch updated**
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```

### Local Development

```bash
# Run a specific pattern
go run main.go -pattern=basic

# Run all patterns
go run main.go -all

# Run tests
go test ./...

# Run tests with race detection
go test -race ./...

# Build
go build

# Run linter (if you have golangci-lint installed)
golangci-lint run
```

## Contributing Guidelines

### Code Style

We follow standard Go conventions:

- **Formatting**: Use `gofmt` or `goimports`
- **Naming**: Follow Go naming conventions
- **Documentation**: All exported functions/types must have comments
- **Error Handling**: Proper error handling, no panic in examples
- **Package Structure**: Follow the existing structure

### Example of Good Code Style

```go
// Package example demonstrates good coding practices for concurrency patterns.
package example

import (
    "context"
    "fmt"
    "time"
)

// Worker represents a concurrent worker that processes jobs.
type Worker struct {
    id   int
    jobs <-chan Job
}

// NewWorker creates a new worker with the given ID and job channel.
func NewWorker(id int, jobs <-chan Job) *Worker {
    return &Worker{
        id:   id,
        jobs: jobs,
    }
}

// Example_WorkerPattern demonstrates the worker pattern with proper
// resource cleanup and error handling.
func Example_WorkerPattern() {
    fmt.Println("\n=== Worker Pattern ===")
    
    // Implementation here...
}
```

## Adding New Patterns

### Structure for New Patterns

1. **Choose the right package** based on complexity:
   - `patterns/basic/` - Fundamental concepts
   - `patterns/channel/` - Channel-based patterns
   - `patterns/advance/` - Complex patterns

2. **File naming**: Use descriptive names like `worker_pool.go`

3. **Function naming**: Use `Example_PatternName()` format

4. **Include documentation**:
   ```go
   // Example_NewPattern demonstrates how to implement [pattern name].
   // This pattern is useful when you need to [describe use case].
   func Example_NewPattern() {
       fmt.Println("\n=== New Pattern ===")
       
       // Clear, commented implementation
   }
   ```

### New Pattern Checklist

- [ ] Add the pattern implementation
- [ ] Include clear comments explaining the concept
- [ ] Add example output
- [ ] Add pattern to appropriate `run*Patterns()` in `main.go`
- [ ] Add pattern to help text in `main.go`
- [ ] Write tests if applicable
- [ ] Update README.md if it's a significant addition

## Testing

### Writing Tests

```go
func TestNewPattern(t *testing.T) {
    // Test your pattern here
    // Focus on race conditions and edge cases
}

func TestNewPattern_Concurrent(t *testing.T) {
    // Test concurrent behavior
    // Use race detector: go test -race
}

func BenchmarkNewPattern(b *testing.B) {
    // Benchmark if performance matters
}
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with race detection (important for concurrency!)
go test -race ./...

# Run specific test
go test -run TestNewPattern ./patterns/...

# Run benchmarks
go test -bench=. ./...
```

## Documentation

### Code Comments

- **Package level**: Explain what the package does
- **Function level**: Explain what the function demonstrates
- **Inline comments**: Explain complex concurrency concepts
- **Example output**: Show expected output in comments

### README Updates

If adding significant features:
- Update the patterns list
- Add usage examples
- Update the project structure section

## Pull Request Process

### Before Submitting

1. **Test your changes**
   ```bash
   go test -race ./...
   go build
   ./go-concurrency-patterns -pattern=your-pattern
   ```

2. **Check formatting**
   ```bash
   gofmt -w .
   ```

3. **Update documentation**
   - Add/update comments
   - Update README if needed
   - Update main.go if adding new patterns

### PR Description Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New pattern
- [ ] Documentation update
- [ ] Performance improvement

## Testing
- [ ] Tests pass locally
- [ ] Tested with race detector
- [ ] Manual testing done

## Checklist
- [ ] Code follows project style
- [ ] Self-review completed
- [ ] Documentation updated
- [ ] Tests added/updated
```

### Review Process

1. Automated checks must pass
2. At least one maintainer review
3. All conversations resolved
4. Up-to-date with main branch

## Community Guidelines

### Be Respectful
- Welcome newcomers
- Be patient with questions
- Provide constructive feedback
- Respect different experience levels

### Learning Focus
Remember this is an educational project:
- Prefer clear, understandable code over clever optimizations
- Include explanatory comments
- Focus on demonstrating concepts clearly
- Help others learn

### Communication
- Use clear, descriptive commit messages
- Ask questions if something is unclear
- Provide context in issues and PRs
- Be responsive to feedback

## Questions?

- **General questions**: Open a [GitHub Discussion](https://github.com/anwarul/go-concurrency-patterns/discussions)
- **Bug reports**: [Open an issue](https://github.com/anwarul/go-concurrency-patterns/issues)
- **Feature requests**: [Open an issue](https://github.com/anwarul/go-concurrency-patterns/issues)

## Recognition

Contributors will be recognized in:
- GitHub contributors list
- Future README acknowledgments
- Release notes for significant contributions

---

Thank you for contributing to Go Concurrency Patterns! 🚀

Your contributions help developers worldwide learn Go concurrency better.
