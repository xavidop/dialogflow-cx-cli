// Package profilenlu defines the format of the suite and test files of the NLU
// profiler.
package profilenlu

// Check is a check of a test: an input and the result it must produce.
type Check struct {
	ID       string    `yaml:"id"`
	Input    *Input    `yaml:"input"`
	Validate *Validate `yaml:"validate"`
}
