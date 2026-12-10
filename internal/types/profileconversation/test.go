package profileconversation

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Test is a test file of the conversation profiler: a conversation in a locale.
type Test struct {
	Name         string         `yaml:"name"`
	Description  string         `yaml:"description"`
	LocaleID     string         `yaml:"localeId"`
	Interactions []*Interaction `yaml:"interactions"`
}

// NewTest reads a test from a YAML file.
func NewTest(file string) (*Test, error) {
	test := &Test{}

	yfile, err := os.ReadFile(file)
	if err != nil {
		return test, err
	}

	err = yaml.Unmarshal(yfile, &test)
	if err != nil {
		return test, err
	}
	return test, nil
}
