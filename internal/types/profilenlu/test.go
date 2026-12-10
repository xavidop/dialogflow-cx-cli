package profilenlu

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Test is a test file of the NLU profiler: a list of checks in a locale.
type Test struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	LocaleID    string   `yaml:"localeId"`
	Checks      []*Check `yaml:"checks"`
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
