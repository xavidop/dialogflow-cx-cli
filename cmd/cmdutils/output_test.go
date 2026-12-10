package cmdutils

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
)

// setOutput sets the output format for the duration of a test.
func setOutput(t *testing.T, format string) {
	t.Helper()
	previous := global.Output
	global.Output = format
	t.Cleanup(func() { global.Output = previous })
}

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestReadMessage(t *testing.T) {
	want := &cxpb.Webhook{
		DisplayName: "my-webhook",
		Timeout:     durationpb.New(5_000_000_000),
		Webhook: &cxpb.Webhook_GenericWebService_{
			GenericWebService: &cxpb.Webhook_GenericWebService{Uri: "https://example.com"},
		},
	}

	tests := []struct {
		name    string
		file    string
		content string
	}{
		{
			name: "yaml with the field names of the REST API",
			file: "webhook.yaml",
			content: `displayName: my-webhook
timeout: 5s
genericWebService:
  uri: https://example.com
`,
		},
		{
			name: "yaml with the field names of the protocol buffers",
			file: "webhook.yml",
			content: `display_name: my-webhook
timeout: 5s
generic_web_service:
  uri: https://example.com
`,
		},
		{
			name:    "json",
			file:    "webhook.json",
			content: `{"displayName": "my-webhook", "timeout": "5s", "genericWebService": {"uri": "https://example.com"}}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := &cxpb.Webhook{}
			if err := ReadMessage(writeFile(t, test.file, test.content), got); err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestReadMessageErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{name: "unknown field", content: "displayNme: my-webhook\n", want: "does not describe a valid resource"},
		{name: "broken file", content: "displayName: [\n", want: "is not valid JSON or YAML"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ReadMessage(writeFile(t, "webhook.yaml", test.content), &cxpb.Webhook{})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got error %v, want one with %q", err, test.want)
			}
		})
	}

	if err := ReadMessage(filepath.Join(t.TempDir(), "missing.yaml"), &cxpb.Webhook{}); err == nil {
		t.Error("a missing file was read without an error")
	}
}

func TestPrintMessageRoundTrips(t *testing.T) {
	page := &cxpb.Page{
		Name:        "projects/p/locations/l/agents/a/flows/f/pages/pg",
		DisplayName: "my-page",
		EntryFulfillment: &cxpb.Fulfillment{
			Messages: []*cxpb.ResponseMessage{{
				Message: &cxpb.ResponseMessage_Text_{Text: &cxpb.ResponseMessage_Text{Text: []string{"Hi <there> & welcome"}}},
			}},
		},
	}

	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			setOutput(t, format)

			var output bytes.Buffer
			if err := PrintMessage(&output, page); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), "Hi <there> & welcome") {
				t.Errorf("the text was escaped in the output:\n%s", output.String())
			}

			// What a get command prints can be passed to create or update.
			got := &cxpb.Page{}
			if err := ReadMessage(writeFile(t, "page."+format, output.String()), got); err != nil {
				t.Fatalf("the output cannot be read back: %v\n%s", err, output.String())
			}
			if !proto.Equal(got, page) {
				t.Errorf("got %v, want %v", got, page)
			}
		})
	}
}

func TestPrintMessageWritesNumbersAsNumbers(t *testing.T) {
	setOutput(t, "text")
	settings := &cxpb.NluSettings{ClassificationThreshold: 0.3}

	var output bytes.Buffer
	if err := PrintMessage(&output, settings); err != nil {
		t.Fatal(err)
	}

	if got, want := output.String(), "classificationThreshold: 0.3\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPrintMessages(t *testing.T) {
	pages := []*cxpb.Page{
		{Name: "projects/p/locations/l/agents/a/flows/f/pages/1", DisplayName: "first"},
		{Name: "projects/p/locations/l/agents/a/flows/f/pages/2", DisplayName: "second page"},
	}

	t.Run("text", func(t *testing.T) {
		setOutput(t, "text")

		var output bytes.Buffer
		if err := PrintMessages(&output, pages); err != nil {
			t.Fatal(err)
		}

		want := "DISPLAY NAME  NAME\n" +
			"first         projects/p/locations/l/agents/a/flows/f/pages/1\n" +
			"second page   projects/p/locations/l/agents/a/flows/f/pages/2\n"
		if output.String() != want {
			t.Errorf("got:\n%s\nwant:\n%s", output.String(), want)
		}
	})

	t.Run("text without display names", func(t *testing.T) {
		setOutput(t, "text")
		deployments := []*cxpb.Deployment{{Name: "projects/p/locations/l/agents/a/environments/e/deployments/1"}}

		var output bytes.Buffer
		if err := PrintMessages(&output, deployments); err != nil {
			t.Fatal(err)
		}

		want := "NAME\nprojects/p/locations/l/agents/a/environments/e/deployments/1\n"
		if output.String() != want {
			t.Errorf("got:\n%s\nwant:\n%s", output.String(), want)
		}
	})

	t.Run("json", func(t *testing.T) {
		setOutput(t, "json")

		var output bytes.Buffer
		if err := PrintMessages(&output, pages); err != nil {
			t.Fatal(err)
		}

		want := `[
  {
    "displayName": "first",
    "name": "projects/p/locations/l/agents/a/flows/f/pages/1"
  },
  {
    "displayName": "second page",
    "name": "projects/p/locations/l/agents/a/flows/f/pages/2"
  }
]
`
		if output.String() != want {
			t.Errorf("got:\n%s\nwant:\n%s", output.String(), want)
		}
	})

	t.Run("empty json list", func(t *testing.T) {
		setOutput(t, "json")

		var output bytes.Buffer
		if err := PrintMessages(&output, []*cxpb.Page{}); err != nil {
			t.Fatal(err)
		}
		if output.String() != "[]\n" {
			t.Errorf("got %q, want an empty JSON array", output.String())
		}
	})
}

func TestKindWording(t *testing.T) {
	tests := []struct {
		kind, plural, withArticle, title string
	}{
		{"page", "pages", "a page", "Page"},
		{"entity type", "entity types", "an entity type", "Entity type"},
		{"security settings", "security settings", "security settings", "Security settings"},
	}

	for _, test := range tests {
		if got := Plural(test.kind); got != test.plural {
			t.Errorf("Plural(%q) = %q, want %q", test.kind, got, test.plural)
		}
		if got := WithArticle(test.kind); got != test.withArticle {
			t.Errorf("WithArticle(%q) = %q, want %q", test.kind, got, test.withArticle)
		}
		if got := Title(test.kind); got != test.title {
			t.Errorf("Title(%q) = %q, want %q", test.kind, got, test.title)
		}
	}
}
