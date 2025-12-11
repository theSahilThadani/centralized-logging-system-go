package generators

// LogGenerator interface for all log generators
type LogGenerator interface {
	// Generate creates a new log message
	Generate() string
	// Name returns the generator name
	Name() string
}
