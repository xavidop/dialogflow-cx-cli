// Package vertexai generates text with Gemini models on Vertex AI through
// Genkit Go. The profilers use it to turn a "prompt" input into a user
// utterance.
package vertexai

import (
	"context"
	"fmt"
	"os"
	"sync"

	"cloud.google.com/go/auth/credentials"
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
)

const (
	// DefaultModel is the Gemini model used when ModelEnvVar is not set.
	DefaultModel = "gemini-3.8-flash"
	// DefaultLocation is the Vertex AI location used when neither
	// GOOGLE_CLOUD_LOCATION nor GOOGLE_CLOUD_REGION is set.
	DefaultLocation = "global"
	// ModelEnvVar overrides the model, so a retired default never needs a
	// new release to work around.
	ModelEnvVar = "CXCLI_VERTEXAI_MODEL"

	cloudPlatformScope = "https://www.googleapis.com/auth/cloud-platform"
)

// TextGenerator generates text with a Gemini model on Vertex AI.
//
// The Genkit instance is created on first use, so suites that never use a
// "prompt" input do not need the Vertex AI API enabled.
type TextGenerator struct {
	projectID string

	once sync.Once
	g    *genkit.Genkit
	err  error
}

// NewTextGenerator returns a generator for the given Google Cloud project.
func NewTextGenerator(projectID string) *TextGenerator {
	return &TextGenerator{projectID: projectID}
}

// GenerateText sends the prompt to the model and returns its text answer.
func (t *TextGenerator) GenerateText(ctx context.Context, prompt string) (string, error) {
	t.once.Do(func() { t.g, t.err = initGenkit(ctx, t.projectID) })
	if t.err != nil {
		return "", t.err
	}

	// The prompt goes in as a plain user message so that characters such as
	// "%" or "{{" in a user-written prompt are never treated as a template.
	return genkit.GenerateText(ctx, t.g,
		ai.WithModelName("vertexai/"+modelName()),
		ai.WithMessages(ai.NewUserTextMessage(prompt)),
	)
}

func modelName() string {
	if model := os.Getenv(ModelEnvVar); model != "" {
		return model
	}
	return DefaultModel
}

func location() string {
	for _, env := range []string{"GOOGLE_CLOUD_LOCATION", "GOOGLE_CLOUD_REGION"} {
		if value := os.Getenv(env); value != "" {
			return value
		}
	}
	return DefaultLocation
}

func initGenkit(ctx context.Context, projectID string) (g *genkit.Genkit, err error) {
	plugin := &googlegenai.VertexAI{
		ProjectID: projectID,
		Location:  location(),
	}

	if global.Credentials != "" {
		creds, err := credentials.NewCredentialsFromFile(
			credentials.CredType(global.CredentialsType),
			global.Credentials,
			&credentials.DetectOptions{Scopes: []string{cloudPlatformScope}},
		)
		if err != nil {
			return nil, fmt.Errorf("loading credentials for Vertex AI: %w", err)
		}
		plugin.Credentials = creds
	}

	// genkit.Init panics when a plugin cannot be initialized (for example
	// when no credentials are found). Report that as an error instead.
	defer func() {
		if r := recover(); r != nil {
			g, err = nil, fmt.Errorf("initializing Vertex AI: %v", r)
		}
	}()

	return genkit.Init(ctx, genkit.WithPlugins(plugin)), nil
}
