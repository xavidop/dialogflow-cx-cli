package cx

import (
	"context"
	"fmt"
	"sort"
	"strings"

	cx "cloud.google.com/go/dialogflow/cx/apiv3beta1"
	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// This file holds the operations that are not part of the standard list,
// get, create, update and delete set. They address resources with the same
// flag values and identifiers as the standard operations.

// parseEnum converts a command line value such as "json" or
// "page-transition" to the value of a protobuf enum. An empty value is the
// unspecified value of the enum, which lets the API apply its default.
func parseEnum[E ~int32](values map[string]int32, value, what string) (E, error) {
	return parsePrefixedEnum[E](values, "", value, what)
}

// parsePrefixedEnum is parseEnum for the enums whose values share a prefix
// that is not typed in the command line, such as AUDIO_ENCODING_.
func parsePrefixedEnum[E ~int32](values map[string]int32, prefix, value, what string) (E, error) {
	if value == "" {
		return 0, nil
	}

	key := prefix + strings.ToUpper(strings.ReplaceAll(value, "-", "_"))
	// Some formats are called JSON in one request and JSON_PACKAGE in another.
	for _, candidate := range []string{key, key + "_PACKAGE"} {
		if number, ok := values[candidate]; ok {
			return E(number), nil
		}
	}

	var possible []string
	for name := range values {
		if !strings.HasSuffix(name, "_UNSPECIFIED") {
			name = strings.TrimPrefix(name, prefix)
			possible = append(possible, strings.ToLower(strings.ReplaceAll(name, "_", "-")))
		}
	}
	sort.Strings(possible)
	return 0, fmt.Errorf("invalid %s %q. Possible values: %s", what, value, strings.Join(possible, ", "))
}

// findAll resolves the names of the resources identified by ids in parent.
func findAll[C Closer, T Message](ctx context.Context, r *Resource[C, T], c C, parent string, ids []string) ([]string, error) {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		name, err := r.find(ctx, c, parent, id)
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, nil
}

// Agents

// ValidateAgent validates the agent and returns the validation result.
func ValidateAgent(ctx context.Context, v Values, agent, languageCode string) (*cxpb.AgentValidationResult, error) {
	return WithResource(ctx, Agents, v, agent, func(c *cx.AgentsClient, name string) (*cxpb.AgentValidationResult, error) {
		return c.ValidateAgent(ctx, &cxpb.ValidateAgentRequest{Name: name, LanguageCode: languageCode})
	})
}

// GetAgentValidationResult returns the latest validation result of the agent.
func GetAgentValidationResult(ctx context.Context, v Values, agent, languageCode string) (*cxpb.AgentValidationResult, error) {
	return WithResource(ctx, Agents, v, agent, func(c *cx.AgentsClient, name string) (*cxpb.AgentValidationResult, error) {
		return c.GetAgentValidationResult(ctx, &cxpb.GetAgentValidationResultRequest{
			Name:         name + "/validationResult",
			LanguageCode: languageCode,
		})
	})
}

// GetGenerativeSettings returns the generative settings of the agent.
func GetGenerativeSettings(ctx context.Context, v Values, agent, languageCode string) (*cxpb.GenerativeSettings, error) {
	return WithResource(ctx, Agents, v, agent, func(c *cx.AgentsClient, name string) (*cxpb.GenerativeSettings, error) {
		return c.GetGenerativeSettings(ctx, &cxpb.GetGenerativeSettingsRequest{
			Name:         name + "/generativeSettings",
			LanguageCode: languageCode,
		})
	})
}

// UpdateGenerativeSettings updates the generative settings of the agent
// with the fields of settings that paths names. Without paths, the fields
// set in settings are updated.
func UpdateGenerativeSettings(ctx context.Context, v Values, agent string, settings *cxpb.GenerativeSettings, paths []string) (*cxpb.GenerativeSettings, error) {
	return WithResource(ctx, Agents, v, agent, func(c *cx.AgentsClient, name string) (*cxpb.GenerativeSettings, error) {
		settings.Name = name + "/generativeSettings"
		if len(paths) == 0 {
			paths = PopulatedPaths(settings)
		}
		return c.UpdateGenerativeSettings(ctx, &cxpb.UpdateGenerativeSettingsRequest{
			GenerativeSettings: settings,
			UpdateMask:         &fieldmaskpb.FieldMask{Paths: paths},
		})
	})
}

// Flows

// ValidateFlow validates the flow and returns the validation result.
func ValidateFlow(ctx context.Context, v Values, flow, languageCode string) (*cxpb.FlowValidationResult, error) {
	return WithResource(ctx, Flows, v, flow, func(c *cx.FlowsClient, name string) (*cxpb.FlowValidationResult, error) {
		return c.ValidateFlow(ctx, &cxpb.ValidateFlowRequest{Name: name, LanguageCode: languageCode})
	})
}

// GetFlowValidationResult returns the latest validation result of the flow.
func GetFlowValidationResult(ctx context.Context, v Values, flow, languageCode string) (*cxpb.FlowValidationResult, error) {
	return WithResource(ctx, Flows, v, flow, func(c *cx.FlowsClient, name string) (*cxpb.FlowValidationResult, error) {
		return c.GetFlowValidationResult(ctx, &cxpb.GetFlowValidationResultRequest{
			Name:         name + "/validationResult",
			LanguageCode: languageCode,
		})
	})
}

// ExportFlow exports the flow. With a uri the flow is written to Cloud
// Storage, and otherwise its content is returned.
func ExportFlow(ctx context.Context, v Values, flow, uri string, includeReferencedFlows bool) ([]byte, error) {
	return WithResource(ctx, Flows, v, flow, func(c *cx.FlowsClient, name string) ([]byte, error) {
		operation, err := c.ExportFlow(ctx, &cxpb.ExportFlowRequest{
			Name:                   name,
			FlowUri:                uri,
			IncludeReferencedFlows: includeReferencedFlows,
		})
		if err != nil {
			return nil, err
		}
		response, err := operation.Wait(ctx)
		if err != nil {
			return nil, err
		}
		return response.GetFlowContent(), nil
	})
}

// ImportFlow imports a flow into the agent, from the content or, when it is
// given, from the Cloud Storage uri.
func ImportFlow(ctx context.Context, v Values, content []byte, uri, importOption string) (*cxpb.ImportFlowResponse, error) {
	option, err := parseEnum[cxpb.ImportFlowRequest_ImportOption](cxpb.ImportFlowRequest_ImportOption_value, importOption, "import option")
	if err != nil {
		return nil, err
	}

	return WithParent(ctx, Flows, v, func(c *cx.FlowsClient, parent string) (*cxpb.ImportFlowResponse, error) {
		request := &cxpb.ImportFlowRequest{Parent: parent, ImportOption: option}
		if uri != "" {
			request.Flow = &cxpb.ImportFlowRequest_FlowUri{FlowUri: uri}
		} else {
			request.Flow = &cxpb.ImportFlowRequest_FlowContent{FlowContent: content}
		}

		operation, err := c.ImportFlow(ctx, request)
		if err != nil {
			return nil, err
		}
		return operation.Wait(ctx)
	})
}

// Flow versions

// LoadVersion loads the resources of the flow version into the draft flow.
func LoadVersion(ctx context.Context, v Values, version string, allowOverrideAgentResources bool) error {
	_, err := WithResource(ctx, Versions, v, version, func(c *cx.VersionsClient, name string) (struct{}, error) {
		operation, err := c.LoadVersion(ctx, &cxpb.LoadVersionRequest{
			Name:                        name,
			AllowOverrideAgentResources: allowOverrideAgentResources,
		})
		if err != nil {
			return struct{}{}, err
		}
		return struct{}{}, operation.Wait(ctx)
	})
	return err
}

// CompareVersions compares two versions of a flow. The version "draft"
// stands for the draft of the flow.
func CompareVersions(ctx context.Context, v Values, base, target, languageCode string) (*cxpb.CompareVersionsResponse, error) {
	return WithParent(ctx, Versions, v, func(c *cx.VersionsClient, parent string) (*cxpb.CompareVersionsResponse, error) {
		names := make([]string, 0, 2)
		for _, version := range []string{base, target} {
			if version == "draft" {
				names = append(names, parent+"/versions/draft")
				continue
			}
			name, err := Versions.find(ctx, c, parent, version)
			if err != nil {
				return nil, err
			}
			names = append(names, name)
		}

		return c.CompareVersions(ctx, &cxpb.CompareVersionsRequest{
			BaseVersion:   names[0],
			TargetVersion: names[1],
			LanguageCode:  languageCode,
		})
	})
}

// Intents

// ExportIntents exports the intents, or every intent of the agent when
// none is given. With a uri the intents are written to Cloud Storage, and
// otherwise their content is returned.
func ExportIntents(ctx context.Context, v Values, intents []string, uri, format string) ([]byte, error) {
	dataFormat, err := parseEnum[cxpb.ExportIntentsRequest_DataFormat](cxpb.ExportIntentsRequest_DataFormat_value, format, "export format")
	if err != nil {
		return nil, err
	}

	return WithParent(ctx, Intents, v, func(c *cx.IntentsClient, parent string) ([]byte, error) {
		if len(intents) == 0 {
			all, err := Collect(Intents.List(ctx, c, parent, Options{}))
			if err != nil {
				return nil, err
			}
			for _, intent := range all {
				intents = append(intents, intent.GetName())
			}
		}
		names, err := findAll(ctx, Intents, c, parent, intents)
		if err != nil {
			return nil, err
		}

		request := &cxpb.ExportIntentsRequest{Parent: parent, Intents: names, DataFormat: dataFormat}
		if uri != "" {
			request.Destination = &cxpb.ExportIntentsRequest_IntentsUri{IntentsUri: uri}
		} else {
			request.Destination = &cxpb.ExportIntentsRequest_IntentsContentInline{IntentsContentInline: true}
		}

		operation, err := c.ExportIntents(ctx, request)
		if err != nil {
			return nil, err
		}
		response, err := operation.Wait(ctx)
		if err != nil {
			return nil, err
		}
		return response.GetIntentsContent().GetContent(), nil
	})
}

// ImportIntents imports intents into the agent, from the content or, when
// it is given, from the Cloud Storage uri.
func ImportIntents(ctx context.Context, v Values, content []byte, uri, mergeOption string) (*cxpb.ImportIntentsResponse, error) {
	option, err := parseEnum[cxpb.ImportIntentsRequest_MergeOption](cxpb.ImportIntentsRequest_MergeOption_value, mergeOption, "merge option")
	if err != nil {
		return nil, err
	}

	return WithParent(ctx, Intents, v, func(c *cx.IntentsClient, parent string) (*cxpb.ImportIntentsResponse, error) {
		request := &cxpb.ImportIntentsRequest{Parent: parent, MergeOption: option}
		if uri != "" {
			request.Intents = &cxpb.ImportIntentsRequest_IntentsUri{IntentsUri: uri}
		} else {
			request.Intents = &cxpb.ImportIntentsRequest_IntentsContent{IntentsContent: &cxpb.InlineSource{Content: content}}
		}

		operation, err := c.ImportIntents(ctx, request)
		if err != nil {
			return nil, err
		}
		return operation.Wait(ctx)
	})
}

// Entity types

// ExportEntityTypes exports the entity types, or every entity type of the
// agent when none is given. With a uri the entity types are written to
// Cloud Storage, and otherwise their content is returned.
func ExportEntityTypes(ctx context.Context, v Values, entityTypes []string, uri, format, languageCode string) ([]byte, error) {
	dataFormat, err := parseEnum[cxpb.ExportEntityTypesRequest_DataFormat](cxpb.ExportEntityTypesRequest_DataFormat_value, format, "export format")
	if err != nil {
		return nil, err
	}

	return WithParent(ctx, EntityTypes, v, func(c *cx.EntityTypesClient, parent string) ([]byte, error) {
		if len(entityTypes) == 0 {
			all, err := Collect(EntityTypes.List(ctx, c, parent, Options{}))
			if err != nil {
				return nil, err
			}
			for _, entityType := range all {
				entityTypes = append(entityTypes, entityType.GetName())
			}
		}
		names, err := findAll(ctx, EntityTypes, c, parent, entityTypes)
		if err != nil {
			return nil, err
		}

		request := &cxpb.ExportEntityTypesRequest{
			Parent:       parent,
			EntityTypes:  names,
			DataFormat:   dataFormat,
			LanguageCode: languageCode,
		}
		if uri != "" {
			request.Destination = &cxpb.ExportEntityTypesRequest_EntityTypesUri{EntityTypesUri: uri}
		} else {
			request.Destination = &cxpb.ExportEntityTypesRequest_EntityTypesContentInline{EntityTypesContentInline: true}
		}

		operation, err := c.ExportEntityTypes(ctx, request)
		if err != nil {
			return nil, err
		}
		response, err := operation.Wait(ctx)
		if err != nil {
			return nil, err
		}
		return response.GetEntityTypesContent().GetContent(), nil
	})
}

// ImportEntityTypes imports entity types into the agent, from the content
// or, when it is given, from the Cloud Storage uri.
func ImportEntityTypes(ctx context.Context, v Values, content []byte, uri, mergeOption, targetEntityType string) (*cxpb.ImportEntityTypesResponse, error) {
	option, err := parseEnum[cxpb.ImportEntityTypesRequest_MergeOption](cxpb.ImportEntityTypesRequest_MergeOption_value, mergeOption, "merge option")
	if err != nil {
		return nil, err
	}

	return WithParent(ctx, EntityTypes, v, func(c *cx.EntityTypesClient, parent string) (*cxpb.ImportEntityTypesResponse, error) {
		request := &cxpb.ImportEntityTypesRequest{Parent: parent, MergeOption: option}
		if targetEntityType != "" {
			target, err := EntityTypes.find(ctx, c, parent, targetEntityType)
			if err != nil {
				return nil, err
			}
			request.TargetEntityType = target
		}
		if uri != "" {
			request.EntityTypes = &cxpb.ImportEntityTypesRequest_EntityTypesUri{EntityTypesUri: uri}
		} else {
			request.EntityTypes = &cxpb.ImportEntityTypesRequest_EntityTypesContent{EntityTypesContent: &cxpb.InlineSource{Content: content}}
		}

		operation, err := c.ImportEntityTypes(ctx, request)
		if err != nil {
			return nil, err
		}
		return operation.Wait(ctx)
	})
}

// Environments

// LookupEnvironmentHistory returns the history of the environment.
func LookupEnvironmentHistory(ctx context.Context, v Values, environment string) ([]*cxpb.Environment, error) {
	return WithResource(ctx, Environments, v, environment, func(c *cx.EnvironmentsClient, name string) ([]*cxpb.Environment, error) {
		return Collect[*cxpb.Environment](c.LookupEnvironmentHistory(ctx, &cxpb.LookupEnvironmentHistoryRequest{Name: name}))
	})
}

// DeployFlow deploys a flow version to the environment. The flow version
// is addressed by the start-flow value in v and its name.
func DeployFlow(ctx context.Context, v Values, environment, version string) (*cxpb.DeployFlowResponse, error) {
	flowVersion, err := Versions.Name(ctx, v, version)
	if err != nil {
		return nil, err
	}

	return WithResource(ctx, Environments, v, environment, func(c *cx.EnvironmentsClient, name string) (*cxpb.DeployFlowResponse, error) {
		operation, err := c.DeployFlow(ctx, &cxpb.DeployFlowRequest{Environment: name, FlowVersion: flowVersion})
		if err != nil {
			return nil, err
		}
		return operation.Wait(ctx)
	})
}

// Experiments

// StartExperiment starts the experiment.
func StartExperiment(ctx context.Context, v Values, experiment string) (*cxpb.Experiment, error) {
	return WithResource(ctx, Experiments, v, experiment, func(c *cx.ExperimentsClient, name string) (*cxpb.Experiment, error) {
		return c.StartExperiment(ctx, &cxpb.StartExperimentRequest{Name: name})
	})
}

// StopExperiment stops the experiment.
func StopExperiment(ctx context.Context, v Values, experiment string) (*cxpb.Experiment, error) {
	return WithResource(ctx, Experiments, v, experiment, func(c *cx.ExperimentsClient, name string) (*cxpb.Experiment, error) {
		return c.StopExperiment(ctx, &cxpb.StopExperimentRequest{Name: name})
	})
}

// Playbooks

// ExportPlaybook exports the playbook. With a uri the playbook is written
// to Cloud Storage, and otherwise its content is returned.
func ExportPlaybook(ctx context.Context, v Values, playbook, uri, format string) ([]byte, error) {
	dataFormat, err := parseEnum[cxpb.ExportPlaybookRequest_DataFormat](cxpb.ExportPlaybookRequest_DataFormat_value, format, "export format")
	if err != nil {
		return nil, err
	}

	return WithResource(ctx, Playbooks, v, playbook, func(c *cx.PlaybooksClient, name string) ([]byte, error) {
		operation, err := c.ExportPlaybook(ctx, &cxpb.ExportPlaybookRequest{Name: name, PlaybookUri: uri, DataFormat: dataFormat})
		if err != nil {
			return nil, err
		}
		response, err := operation.Wait(ctx)
		if err != nil {
			return nil, err
		}
		return response.GetPlaybookContent(), nil
	})
}

// ImportPlaybook imports a playbook into the agent, from the content or,
// when it is given, from the Cloud Storage uri.
func ImportPlaybook(ctx context.Context, v Values, content []byte, uri string) (*cxpb.ImportPlaybookResponse, error) {
	return WithParent(ctx, Playbooks, v, func(c *cx.PlaybooksClient, parent string) (*cxpb.ImportPlaybookResponse, error) {
		request := &cxpb.ImportPlaybookRequest{Parent: parent}
		if uri != "" {
			request.Playbook = &cxpb.ImportPlaybookRequest_PlaybookUri{PlaybookUri: uri}
		} else {
			request.Playbook = &cxpb.ImportPlaybookRequest_PlaybookContent{PlaybookContent: content}
		}

		operation, err := c.ImportPlaybook(ctx, request)
		if err != nil {
			return nil, err
		}
		return operation.Wait(ctx)
	})
}

// RestorePlaybookVersion restores the playbook to the given version.
func RestorePlaybookVersion(ctx context.Context, v Values, version string) (*cxpb.RestorePlaybookVersionResponse, error) {
	return WithResource(ctx, PlaybookVersions, v, version, func(c *cx.PlaybooksClient, name string) (*cxpb.RestorePlaybookVersionResponse, error) {
		return c.RestorePlaybookVersion(ctx, &cxpb.RestorePlaybookVersionRequest{Name: name})
	})
}

// Tools

// ExportTools exports the tools, or every tool of the agent when none is
// given. With a uri the tools are written to Cloud Storage, and otherwise
// their content is returned.
func ExportTools(ctx context.Context, v Values, tools []string, uri, format string) ([]byte, error) {
	dataFormat, err := parseEnum[cxpb.ExportToolsRequest_DataFormat](cxpb.ExportToolsRequest_DataFormat_value, format, "export format")
	if err != nil {
		return nil, err
	}

	return WithParent(ctx, Tools, v, func(c *cx.ToolsClient, parent string) ([]byte, error) {
		if len(tools) == 0 {
			all, err := Collect(Tools.List(ctx, c, parent, Options{}))
			if err != nil {
				return nil, err
			}
			for _, tool := range all {
				tools = append(tools, tool.GetName())
			}
		}
		names, err := findAll(ctx, Tools, c, parent, tools)
		if err != nil {
			return nil, err
		}

		request := &cxpb.ExportToolsRequest{Parent: parent, Tools: names, DataFormat: dataFormat}
		if uri != "" {
			request.Destination = &cxpb.ExportToolsRequest_ToolsUri{ToolsUri: uri}
		} else {
			request.Destination = &cxpb.ExportToolsRequest_ToolsContentInline{ToolsContentInline: true}
		}

		operation, err := c.ExportTools(ctx, request)
		if err != nil {
			return nil, err
		}
		response, err := operation.Wait(ctx)
		if err != nil {
			return nil, err
		}
		return response.GetToolsContent().GetContent(), nil
	})
}

// RestoreToolVersion restores the tool to the given version.
func RestoreToolVersion(ctx context.Context, v Values, version string) (*cxpb.RestoreToolVersionResponse, error) {
	return WithResource(ctx, ToolVersions, v, version, func(c *cx.ToolsClient, name string) (*cxpb.RestoreToolVersionResponse, error) {
		return c.RestoreToolVersion(ctx, &cxpb.RestoreToolVersionRequest{Name: name})
	})
}

// Test cases

// environmentName resolves an optional environment. An empty environment
// stays empty, which makes the API use the draft environment.
func environmentName(ctx context.Context, v Values, environment string) (string, error) {
	if environment == "" {
		return "", nil
	}
	return Environments.Name(ctx, v, environment)
}

// RunTestCase runs the test case in the environment, or in the draft
// environment when none is given.
func RunTestCase(ctx context.Context, v Values, testCase, environment string) (*cxpb.RunTestCaseResponse, error) {
	environment, err := environmentName(ctx, v, environment)
	if err != nil {
		return nil, err
	}

	return WithResource(ctx, TestCases, v, testCase, func(c *cx.TestCasesClient, name string) (*cxpb.RunTestCaseResponse, error) {
		operation, err := c.RunTestCase(ctx, &cxpb.RunTestCaseRequest{Name: name, Environment: environment})
		if err != nil {
			return nil, err
		}
		return operation.Wait(ctx)
	})
}

// BatchRunTestCases runs the test cases, or every test case of the agent
// when none is given, in the environment or in the draft environment.
func BatchRunTestCases(ctx context.Context, v Values, testCases []string, environment string) (*cxpb.BatchRunTestCasesResponse, error) {
	environment, err := environmentName(ctx, v, environment)
	if err != nil {
		return nil, err
	}

	return WithParent(ctx, TestCases, v, func(c *cx.TestCasesClient, parent string) (*cxpb.BatchRunTestCasesResponse, error) {
		if len(testCases) == 0 {
			all, err := Collect(TestCases.List(ctx, c, parent, Options{}))
			if err != nil {
				return nil, err
			}
			for _, testCase := range all {
				testCases = append(testCases, testCase.GetName())
			}
		}
		names, err := findAll(ctx, TestCases, c, parent, testCases)
		if err != nil {
			return nil, err
		}

		operation, err := c.BatchRunTestCases(ctx, &cxpb.BatchRunTestCasesRequest{
			Parent:      parent,
			Environment: environment,
			TestCases:   names,
		})
		if err != nil {
			return nil, err
		}
		return operation.Wait(ctx)
	})
}

// CalculateCoverage returns the test coverage of the agent for a coverage
// type: intent, page-transition or transition-route-group.
func CalculateCoverage(ctx context.Context, v Values, coverageType string) (*cxpb.CalculateCoverageResponse, error) {
	coverage, err := parseEnum[cxpb.CalculateCoverageRequest_CoverageType](cxpb.CalculateCoverageRequest_CoverageType_value, coverageType, "coverage type")
	if err != nil {
		return nil, err
	}

	return WithParent(ctx, TestCases, v, func(c *cx.TestCasesClient, parent string) (*cxpb.CalculateCoverageResponse, error) {
		return c.CalculateCoverage(ctx, &cxpb.CalculateCoverageRequest{Agent: parent, Type: coverage})
	})
}

// ExportTestCases exports the test cases of the agent. With a uri the test
// cases are written to Cloud Storage, and otherwise their content is
// returned.
func ExportTestCases(ctx context.Context, v Values, uri, format, filter string) ([]byte, error) {
	dataFormat, err := parseEnum[cxpb.ExportTestCasesRequest_DataFormat](cxpb.ExportTestCasesRequest_DataFormat_value, format, "export format")
	if err != nil {
		return nil, err
	}

	return WithParent(ctx, TestCases, v, func(c *cx.TestCasesClient, parent string) ([]byte, error) {
		request := &cxpb.ExportTestCasesRequest{Parent: parent, DataFormat: dataFormat, Filter: filter}
		if uri != "" {
			request.Destination = &cxpb.ExportTestCasesRequest_GcsUri{GcsUri: uri}
		}

		operation, err := c.ExportTestCases(ctx, request)
		if err != nil {
			return nil, err
		}
		response, err := operation.Wait(ctx)
		if err != nil {
			return nil, err
		}
		return response.GetContent(), nil
	})
}

// ImportTestCases imports test cases into the agent, from the content or,
// when it is given, from the Cloud Storage uri.
func ImportTestCases(ctx context.Context, v Values, content []byte, uri string) (*cxpb.ImportTestCasesResponse, error) {
	return WithParent(ctx, TestCases, v, func(c *cx.TestCasesClient, parent string) (*cxpb.ImportTestCasesResponse, error) {
		request := &cxpb.ImportTestCasesRequest{Parent: parent}
		if uri != "" {
			request.Source = &cxpb.ImportTestCasesRequest_GcsUri{GcsUri: uri}
		} else {
			request.Source = &cxpb.ImportTestCasesRequest_Content{Content: content}
		}

		operation, err := c.ImportTestCases(ctx, request)
		if err != nil {
			return nil, err
		}
		return operation.Wait(ctx)
	})
}
