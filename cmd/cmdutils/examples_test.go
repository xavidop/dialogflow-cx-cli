package cmdutils

import (
	"os"
	"path/filepath"
	"testing"

	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"google.golang.org/protobuf/proto"
)

// TestExampleResourceFiles checks that every file in examples/resources,
// which are the files the documentation shows, describes a valid resource.
func TestExampleResourceFiles(t *testing.T) {
	directory := filepath.Join("..", "..", "examples", "resources")
	examples := map[string]proto.Message{
		"page.yaml":                   &cxpb.Page{},
		"transition-route-group.yaml": &cxpb.TransitionRouteGroup{},
		"playbook.yaml":               &cxpb.Playbook{},
		"playbook-version.yaml":       &cxpb.PlaybookVersion{},
		"example.yaml":                &cxpb.Example{},
		"tool.yaml":                   &cxpb.Tool{},
		"tool-version.yaml":           &cxpb.ToolVersion{},
		"test-case.yaml":              &cxpb.TestCase{},
		"experiment.yaml":             &cxpb.Experiment{},
		"security-settings.yaml":      &cxpb.SecuritySettings{},
		"session-entity-type.yaml":    &cxpb.SessionEntityType{},
		"generative-settings.yaml":    &cxpb.GenerativeSettings{},
		"query-params.yaml":           &cxpb.QueryParameters{},
	}

	files, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if _, ok := examples[file.Name()]; !ok {
			t.Errorf("%s is not checked by this test", file.Name())
		}
	}

	for name, message := range examples {
		t.Run(name, func(t *testing.T) {
			if err := ReadMessage(filepath.Join(directory, name), message); err != nil {
				t.Fatal(err)
			}
			if proto.Size(message) == 0 {
				t.Error("the example is empty")
			}
		})
	}
}
