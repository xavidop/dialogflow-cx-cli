package cx

import (
	"context"
	"fmt"
	"os"

	cx "cloud.google.com/go/dialogflow/cx/apiv3beta1"
	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"

	"github.com/google/uuid"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	"google.golang.org/api/option"
)

// CreateSessionRESTClient creates a client for the sessions service that calls the API over REST.
func CreateSessionRESTClient(locationID string) (*cx.SessionsClient, error) {
	ctx := context.Background()

	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewSessionsRESTClient(ctx, credentials, endpoint)

	}
	return cx.NewSessionsRESTClient(ctx, endpoint)
}

// CreateSessionGRPCClient creates a client for the sessions service that calls the API over gRPC.
func CreateSessionGRPCClient(locationID string) (*cx.SessionsClient, error) {
	ctx := context.Background()

	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewSessionsClient(ctx, credentials, endpoint)

	}
	return cx.NewSessionsClient(ctx, endpoint)
}

// DetectIntentFromText sends a text input to the agent and returns its response.
func DetectIntentFromText(sessionClient *cx.SessionsClient, agent *cxpb.Agent, localeID string, input string, sessionID string) (*cxpb.DetectIntentResponse, error) {
	textInput := cxpb.TextInput{Text: input}
	queryTextInput := cxpb.QueryInput_Text{Text: &textInput}
	queryInput := cxpb.QueryInput{
		Input:        &queryTextInput,
		LanguageCode: localeID,
	}

	response, err := DetectIntent(sessionClient, agent, &queryInput, sessionID)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// DetectIntentFromAudio sends the content of an audio file to the agent and returns its response.
func DetectIntentFromAudio(sessionClient *cx.SessionsClient, agent *cxpb.Agent, localeID string, audioFile string, sessionID string) (*cxpb.DetectIntentResponse, error) {
	dat, err := os.ReadFile(audioFile)
	if err != nil {
		return nil, err
	}

	audioInputConfig := cxpb.InputAudioConfig{
		AudioEncoding:   cxpb.AudioEncoding_AUDIO_ENCODING_LINEAR_16,
		SampleRateHertz: 16000,
	}

	audioInput := cxpb.AudioInput{
		Audio:  dat,
		Config: &audioInputConfig,
	}
	queryAudioInput := cxpb.QueryInput_Audio{
		Audio: &audioInput,
	}
	queryInput := cxpb.QueryInput{
		Input:        &queryAudioInput,
		LanguageCode: localeID,
	}

	response, err := DetectIntent(sessionClient, agent, &queryInput, sessionID)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// DetectIntent sends a query input to the agent and returns its response. A session ID is
// generated when sessionID is empty.
func DetectIntent(sessionClient *cx.SessionsClient, agent *cxpb.Agent, queryinput *cxpb.QueryInput, sessionID string) (*cxpb.DetectIntentResponse, error) {
	if sessionID == "" {
		sessionID = uuid.NewString()
	}
	ctx := context.Background()

	sessionPath := fmt.Sprintf("%s/sessions/%s", agent.GetName(), sessionID)

	request := cxpb.DetectIntentRequest{Session: sessionPath, QueryInput: queryinput}

	response, err := sessionClient.DetectIntent(ctx, &request)
	if err != nil {
		return nil, err
	}

	return response, nil
}
