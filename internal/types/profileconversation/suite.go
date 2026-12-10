package profileconversation

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Suite is a suite file of the conversation profiler: the agent to test and the test
// files to run.
type Suite struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	ProjectID   string   `yaml:"projectId"`
	LocationID  string   `yaml:"locationId"`
	AgentName   string   `yaml:"agentName"`
	Tests       []*Tests `yaml:"tests"`
}

// NewSuite reads a suite from a YAML file.
func NewSuite(file string) (*Suite, error) {
	suite := &Suite{}

	yfile, err := os.ReadFile(file)
	if err != nil {
		return suite, err
	}

	err = yaml.Unmarshal(yfile, &suite)
	if err != nil {
		return suite, err
	}
	return suite, nil
}
