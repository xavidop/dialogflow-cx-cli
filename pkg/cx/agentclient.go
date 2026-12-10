package cx

import (
	"context"
	"errors"
	"fmt"

	cx "cloud.google.com/go/dialogflow/cx/apiv3beta1"
	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"github.com/xavidop/dialogflow-cx-cli/cmd/agent/types"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	"github.com/xavidop/dialogflow-cx-cli/internal/utils"
	"google.golang.org/api/option"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// CreateAgentRESTClient creates a client for the agents service that calls the API over REST.
func CreateAgentRESTClient(locationID string) (*cx.AgentsClient, error) {
	ctx := context.Background()
	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com:443", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewAgentsRESTClient(ctx, credentials, endpoint)
	}
	return cx.NewAgentsRESTClient(ctx, endpoint)
}

// CreateAgentGRPCClient creates a client for the agents service that calls the API over gRPC.
func CreateAgentGRPCClient(locationID string) (*cx.AgentsClient, error) {
	ctx := context.Background()
	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com:443", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewAgentsClient(ctx, credentials, endpoint)
	}
	return cx.NewAgentsClient(ctx, endpoint)
}

// GetAgentIDByName returns the agent that has the given display name.
func GetAgentIDByName(agentClient *cx.AgentsClient, agentName string, projectID string, locationID string) (*cxpb.Agent, error) {
	ctx := context.Background()

	parentPath := fmt.Sprintf("projects/%s/locations/%s", projectID, locationID)

	reqAgentList := &cxpb.ListAgentsRequest{
		Parent: parentPath,
	}

	agents := agentClient.ListAgents(ctx, reqAgentList)

	for agent, err := agents.Next(); err == nil; {
		if agent.DisplayName == agentName {
			return agent, nil
		}
		agent, err = agents.Next()
		if err != nil {
			return nil, err
		}

	}

	return nil, errors.New("agent not found")
}

// ExportAgentByID exports the agent with the given resource name in the given format.
func ExportAgentByID(agentClient *cx.AgentsClient, agentID, exportFormat string) (*cxpb.ExportAgentResponse, error) {
	ctx := context.Background()

	var format cxpb.ExportAgentRequest_DataFormat
	switch exportFormat {
	case "blob":
		format = cxpb.ExportAgentRequest_BLOB
	case "json":
		format = cxpb.ExportAgentRequest_JSON_PACKAGE
	default:
		format = cxpb.ExportAgentRequest_DATA_FORMAT_UNSPECIFIED
	}

	reqAgentExport := &cxpb.ExportAgentRequest{
		Name:       agentID,
		DataFormat: format,
	}

	longRunningOperation, err := agentClient.ExportAgent(ctx, reqAgentExport)
	if err != nil {
		return nil, err
	}

	return longRunningOperation.Wait(ctx)
}

// RestoreAgentByID restores the agent with the given resource name from the content of an
// exported agent.
func RestoreAgentByID(agentClient *cx.AgentsClient, agentID string, agentContent []byte) error {
	ctx := context.Background()

	reqAgentRestore := &cxpb.RestoreAgentRequest{
		Name: agentID,
		Agent: &cxpb.RestoreAgentRequest_AgentContent{
			AgentContent: agentContent,
		},
	}

	longRunningOperation, err := agentClient.RestoreAgent(ctx, reqAgentRestore)
	if err != nil {
		return err
	}

	return longRunningOperation.Wait(ctx)
}

// CreateAgent creates an agent.
func CreateAgent(agentClient *cx.AgentsClient, agentName, locationID, projectID string, createInput *types.CreateUpdateAgent) (*cxpb.Agent, error) {
	ctx := context.Background()
	parentPath := fmt.Sprintf("projects/%s/locations/%s", projectID, locationID)

	advancedSettings := &cxpb.AdvancedSettings{
		LoggingSettings: &cxpb.AdvancedSettings_LoggingSettings{},
	}

	if createInput.EnableStackdriverLogging != "" {
		enableStackdriverLogging, err := utils.ParseBool(createInput.EnableStackdriverLogging)
		if err != nil {
			return nil, err
		}
		advancedSettings.GetLoggingSettings().EnableStackdriverLogging = enableStackdriverLogging
	}

	if createInput.EnableInteractionLogging != "" {
		enableInteractionLogging, err := utils.ParseBool(createInput.EnableInteractionLogging)
		if err != nil {
			return nil, err
		}
		advancedSettings.GetLoggingSettings().EnableInteractionLogging = enableInteractionLogging
	}

	speechToTextSettings := &cxpb.SpeechToTextSettings{}
	if createInput.EnableSpeechAdaptation != "" {
		enableSpeechAdaptation, err := utils.ParseBool(createInput.EnableSpeechAdaptation)
		if err != nil {
			return nil, err
		}
		speechToTextSettings.EnableSpeechAdaptation = enableSpeechAdaptation
	}

	agent := &cxpb.Agent{
		DisplayName:            agentName,
		DefaultLanguageCode:    createInput.DefaultLanguageCode,
		TimeZone:               createInput.TimeZone,
		Description:            createInput.Description,
		SupportedLanguageCodes: createInput.SupportedLanguageCodes,
		AvatarUri:              createInput.AvatarURI,
		AdvancedSettings:       advancedSettings,
		SpeechToTextSettings:   speechToTextSettings,
	}

	if createInput.EnableSpellCorrection != "" {
		enableSpellCorrection, err := utils.ParseBool(createInput.EnableSpellCorrection)
		if err != nil {
			return nil, err
		}
		agent.EnableSpellCorrection = enableSpellCorrection
	}

	reqCreateAgent := &cxpb.CreateAgentRequest{
		Parent: parentPath,
		Agent:  agent,
	}
	return agentClient.CreateAgent(ctx, reqCreateAgent)
}

// UpdateAgent updates an agent.
func UpdateAgent(agentClient *cx.AgentsClient, agentName, locationID, projectID string, updateInput *types.CreateUpdateAgent) (*cxpb.Agent, error) {
	ctx := context.Background()
	paths := []string{}

	agent, err := GetAgentIDByName(agentClient, agentName, projectID, locationID)
	if err != nil {
		return nil, err
	}
	if updateInput.TimeZone != "" {
		agent.TimeZone = updateInput.TimeZone
		paths = append(paths, "time_zone")
	}

	if updateInput.Description != "" {
		agent.Description = updateInput.Description
		paths = append(paths, "description")
	}

	if len(updateInput.SupportedLanguageCodes) > 0 {
		agent.SupportedLanguageCodes = updateInput.SupportedLanguageCodes
		paths = append(paths, "supported_language_codes")
	}

	if updateInput.AvatarURI != "" {
		agent.AvatarUri = updateInput.AvatarURI
		paths = append(paths, "avatar_uri")
	}

	if updateInput.EnableStackdriverLogging != "" {
		enableStackdriverLogging, err := utils.ParseBool(updateInput.EnableStackdriverLogging)
		if err != nil {
			return nil, err
		}
		agent.AdvancedSettings.LoggingSettings.EnableStackdriverLogging = enableStackdriverLogging
		paths = append(paths, "advanced_settings")
	}

	if updateInput.EnableInteractionLogging != "" {
		enableInteractionLogging, err := utils.ParseBool(updateInput.EnableInteractionLogging)
		if err != nil {
			return nil, err
		}
		agent.AdvancedSettings.LoggingSettings.EnableInteractionLogging = enableInteractionLogging
		paths = append(paths, "advanced_settings")
	}

	if updateInput.EnableSpeechAdaptation != "" {
		enableSpeechAdaptation, err := utils.ParseBool(updateInput.EnableSpeechAdaptation)
		if err != nil {
			return nil, err
		}
		agent.SpeechToTextSettings.EnableSpeechAdaptation = enableSpeechAdaptation
		paths = append(paths, "speech_to_text_settings")
	}

	if updateInput.EnableSpellCorrection != "" {
		enableSpellCorrection, err := utils.ParseBool(updateInput.EnableSpellCorrection)
		if err != nil {
			return nil, err
		}
		agent.EnableSpellCorrection = enableSpellCorrection
		paths = append(paths, "enable_spell_correction")
	}

	reqUpdateAgent := &cxpb.UpdateAgentRequest{
		Agent: agent,
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: paths,
		},
	}
	return agentClient.UpdateAgent(ctx, reqUpdateAgent)
}

// DeleteAgent deletes an agent.
func DeleteAgent(agentClient *cx.AgentsClient, agentName, projectID, locationID string) error {
	ctx := context.Background()

	agent, err := GetAgentIDByName(agentClient, agentName, projectID, locationID)
	if err != nil {
		return err
	}

	reqDeleteAgent := &cxpb.DeleteAgentRequest{
		Name: agent.GetName(),
	}
	return agentClient.DeleteAgent(ctx, reqDeleteAgent)
}
