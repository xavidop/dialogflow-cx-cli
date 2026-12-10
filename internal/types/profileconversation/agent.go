// Package profileconversation defines the format of the suite and test files of
// the conversation profiler.
package profileconversation

// Agent is the expected answer of the agent in an interaction: the intent that must
// match and the validations of the response.
type Agent struct {
	Intent   string      `yaml:"intent"`
	Validate []*Validate `yaml:"validate"`
}
