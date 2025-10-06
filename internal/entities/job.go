// Package entities provides common data structures and types
// used across the concurrency patterns examples.
package entities

// Job represents a unit of work to be processed by workers.
type Job struct {
	ID   int    // ID is the unique identifier for this job
	Data string // Data contains the input data to be processed
}
