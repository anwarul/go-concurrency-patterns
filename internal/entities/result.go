package entities

// Result represents the outcome of a processed job.
type Result struct {
	JobID  int    // JobID is the unique identifier of the processed job
	Output string // Output contains the result data from job processing
	Error  error  // Error contains any error that occurred during processing
}

// PipelineResult represents the result of a pipeline stage processing.
type PipelineResult struct {
	Value int   // Value contains the processed result value
	Error error // Error contains any error that occurred during processing
}
