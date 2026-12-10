package cx

import (
	"context"
	"errors"
	"fmt"

	cx "cloud.google.com/go/dialogflow/cx/apiv3beta1"
	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	"github.com/xavidop/dialogflow-cx-cli/internal/utils"
	"google.golang.org/api/option"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// CreateFlowRESTClient creates a client for the flows service that calls the API over REST.
func CreateFlowRESTClient(locationID string) (*cx.FlowsClient, error) {
	ctx := context.Background()
	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com:443", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewFlowsRESTClient(ctx, credentials, endpoint)
	}
	return cx.NewFlowsRESTClient(ctx, endpoint)
}

// CreateFlowGRPCClient creates a client for the flows service that calls the API over gRPC.
func CreateFlowGRPCClient(locationID string) (*cx.FlowsClient, error) {
	ctx := context.Background()
	endpointString := fmt.Sprintf("%s-dialogflow.googleapis.com:443", locationID)
	endpoint := option.WithEndpoint(endpointString)

	if global.Credentials != "" {
		credentials := option.WithAuthCredentialsFile(global.CredentialsType, global.Credentials)
		return cx.NewFlowsClient(ctx, credentials, endpoint)
	}
	return cx.NewFlowsClient(ctx, endpoint)
}

// GetNluModelType converts the name of an NLU model type, "advanced" or "standard", to its API
// value.
func GetNluModelType(nluModelType string) cxpb.NluSettings_ModelType {
	switch nluModelType {
	case "advanced":
		return cxpb.NluSettings_MODEL_TYPE_ADVANCED
	case "standard":
		return cxpb.NluSettings_MODEL_TYPE_STANDARD
	default:
		return cxpb.NluSettings_MODEL_TYPE_UNSPECIFIED
	}
}

// GetNluModelTrainingMode converts the name of an NLU training mode, "manual" or "automatic", to its
// API value.
func GetNluModelTrainingMode(nluModelTrainingMode string) cxpb.NluSettings_ModelTrainingMode {
	switch nluModelTrainingMode {
	case "manual":
		return cxpb.NluSettings_MODEL_TRAINING_MODE_MANUAL
	case "automatic":
		return cxpb.NluSettings_MODEL_TRAINING_MODE_AUTOMATIC
	default:
		return cxpb.NluSettings_MODEL_TRAINING_MODE_UNSPECIFIED
	}
}

// CreateFlow creates a flow.
func CreateFlow(flowClient *cx.FlowsClient, agent *cxpb.Agent, flowName, description, localeID, nluClassificationThreshold, nluModelType, nluModelTrainingMode string) (*cxpb.Flow, error) {
	ctx := context.Background()
	localeToUse := agent.GetDefaultLanguageCode()
	if localeID != "" {
		localeToUse = localeID
	}

	nluClassificationThresholdFloat, err := utils.ParseFloat(nluClassificationThreshold)
	if err != nil {
		return nil, err
	}

	reqCreateFlow := &cxpb.CreateFlowRequest{
		Parent:       agent.GetName(),
		LanguageCode: localeToUse,
		Flow: &cxpb.Flow{
			DisplayName: flowName,
			Description: description,
			NluSettings: &cxpb.NluSettings{
				ModelType:               GetNluModelType(nluModelType),
				ModelTrainingMode:       GetNluModelTrainingMode(nluModelTrainingMode),
				ClassificationThreshold: nluClassificationThresholdFloat,
			},
		},
	}

	return flowClient.CreateFlow(ctx, reqCreateFlow)
}

// UpdateFlow updates a flow.
func UpdateFlow(flowClient *cx.FlowsClient, agent *cxpb.Agent, flowName, description, localeID, nluClassificationThreshold, nluModelType, nluModelTrainingMode string) (*cxpb.Flow, error) {
	ctx := context.Background()
	paths := []string{}

	localeToUse := agent.GetDefaultLanguageCode()
	if localeID != "" {
		localeToUse = localeID
	}

	flow, err := GetFlowIDByName(flowClient, agent, flowName)
	if err != nil {
		return nil, err
	}

	if description != "" {
		flow.Description = description
		paths = append(paths, "description")
	}
	if nluModelType != "" {
		flow.NluSettings.ModelType = GetNluModelType(nluModelType)
		paths = append(paths, "nlu_settings")
	}

	if nluModelTrainingMode != "" {
		flow.NluSettings.ModelTrainingMode = GetNluModelTrainingMode(nluModelTrainingMode)
		paths = append(paths, "nlu_settings")
	}

	if nluClassificationThreshold != "" {
		nluClassificationThresholdFloat, err := utils.ParseFloat(nluClassificationThreshold)
		if err != nil {
			return nil, err
		}
		flow.NluSettings.ClassificationThreshold = nluClassificationThresholdFloat
		paths = append(paths, "nlu_settings")
	}

	reqUpdateFlow := &cxpb.UpdateFlowRequest{
		LanguageCode: localeToUse,
		Flow:         flow,
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: paths,
		},
	}

	return flowClient.UpdateFlow(ctx, reqUpdateFlow)
}

// DeleteFlow deletes a flow.
func DeleteFlow(flowClient *cx.FlowsClient, agent *cxpb.Agent, flowName string) error {
	ctx := context.Background()

	flow, err := GetFlowIDByName(flowClient, agent, flowName)
	if err != nil {
		return err
	}

	reqDeleteFlow := &cxpb.DeleteFlowRequest{
		Name: flow.GetName(),
	}
	return flowClient.DeleteFlow(ctx, reqDeleteFlow)
}

// TrainAll trains every flow of the agent.
func TrainAll(flowClient *cx.FlowsClient, agent *cxpb.Agent) error {
	ctx := context.Background()

	reqList := &cxpb.ListFlowsRequest{
		Parent: agent.GetName(),
	}

	flows := flowClient.ListFlows(ctx, reqList)

	for flow, err := flows.Next(); err == nil; {
		if err := Train(flowClient, agent, flow.GetDisplayName(), flow.GetName()); err != nil {
			return err
		}
		flow, err = flows.Next()
		if flows.PageInfo().Remaining() == 0 {
			return nil
		}
	}

	return nil
}

// Train trains a flow of the agent. The flow is looked up by its display name when
// flowID is empty.
func Train(flowClient *cx.FlowsClient, agent *cxpb.Agent, flowName, flowID string) error {
	ctx := context.Background()
	if flowID == "" {
		flow, err := GetFlowIDByName(flowClient, agent, flowName)
		if err != nil {
			return err
		}
		flowID = flow.GetName()
	}

	reqTrainFlow := &cxpb.TrainFlowRequest{
		Name: flowID,
	}
	op, err := flowClient.TrainFlow(ctx, reqTrainFlow)
	if err != nil {
		return err
	}

	return op.Wait(ctx)
}

// GetFlowIDByName returns the flow that has the given display name.
func GetFlowIDByName(flowClient *cx.FlowsClient, agent *cxpb.Agent, flowName string) (*cxpb.Flow, error) {
	ctx := context.Background()

	reqList := &cxpb.ListFlowsRequest{
		Parent: agent.GetName(),
	}

	flows := flowClient.ListFlows(ctx, reqList)

	for flow, err := flows.Next(); err == nil; {
		if flow.DisplayName == flowName {
			return flow, nil
		}
		flow, err = flows.Next()
		if err != nil {
			return nil, err
		}

	}

	return nil, errors.New("flow not found")
}
