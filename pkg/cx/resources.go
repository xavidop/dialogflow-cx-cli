package cx

import (
	"context"
	"path"

	cx "cloud.google.com/go/dialogflow/cx/apiv3beta1"
	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	longrunningpb "cloud.google.com/go/longrunning/autogen/longrunningpb"
	locationpb "google.golang.org/genproto/googleapis/cloud/location"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// startFlowFlag addresses the flow of a flow version. The flow version
// commands have always called it "start-flow".
var startFlowFlag = Flag{Name: FlagStartFlow, Shorthand: "s", Usage: "Flow name the version belongs to", Required: true}

// Agents are the root of every other Dialogflow CX resource.
var Agents = &Resource[*cx.AgentsClient, *cxpb.Agent]{
	Kind:       "agent",
	Collection: "agents",
	Parent:     Location,
	Flag:       Flag{Name: FlagAgentName, Shorthand: "a", Usage: "Dialogflow CX Agent Name", Required: true},
	NewClient:  cx.NewAgentsClient,
	List: func(ctx context.Context, c *cx.AgentsClient, parent string, _ Options) Iterator[*cxpb.Agent] {
		return c.ListAgents(ctx, &cxpb.ListAgentsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.AgentsClient, name string, _ Options) (*cxpb.Agent, error) {
		return c.GetAgent(ctx, &cxpb.GetAgentRequest{Name: name})
	},
}

// Flows live in an agent.
var Flows = &Resource[*cx.FlowsClient, *cxpb.Flow]{
	Kind:       "flow",
	Collection: "flows",
	Parent:     Agents,
	Flag:       Flag{Name: FlagFlowName, Shorthand: "", Usage: "Flow name", Required: true},
	Localized:  true,
	NewClient:  cx.NewFlowsClient,
	List: func(ctx context.Context, c *cx.FlowsClient, parent string, o Options) Iterator[*cxpb.Flow] {
		return c.ListFlows(ctx, &cxpb.ListFlowsRequest{Parent: parent, LanguageCode: o.LanguageCode})
	},
	Get: func(ctx context.Context, c *cx.FlowsClient, name string, o Options) (*cxpb.Flow, error) {
		return c.GetFlow(ctx, &cxpb.GetFlowRequest{Name: name, LanguageCode: o.LanguageCode})
	},
}

// Pages live in a flow.
var Pages = &Resource[*cx.PagesClient, *cxpb.Page]{
	Kind:       "page",
	Collection: "pages",
	Parent:     Flows,
	Localized:  true,
	Forceable:  true,
	NewClient:  cx.NewPagesClient,
	List: func(ctx context.Context, c *cx.PagesClient, parent string, o Options) Iterator[*cxpb.Page] {
		return c.ListPages(ctx, &cxpb.ListPagesRequest{Parent: parent, LanguageCode: o.LanguageCode})
	},
	Get: func(ctx context.Context, c *cx.PagesClient, name string, o Options) (*cxpb.Page, error) {
		return c.GetPage(ctx, &cxpb.GetPageRequest{Name: name, LanguageCode: o.LanguageCode})
	},
	Create: func(ctx context.Context, c *cx.PagesClient, parent string, msg *cxpb.Page, o Options) (*cxpb.Page, error) {
		return c.CreatePage(ctx, &cxpb.CreatePageRequest{Parent: parent, Page: msg, LanguageCode: o.LanguageCode})
	},
	Update: func(ctx context.Context, c *cx.PagesClient, msg *cxpb.Page, mask *fieldmaskpb.FieldMask, o Options) (*cxpb.Page, error) {
		return c.UpdatePage(ctx, &cxpb.UpdatePageRequest{Page: msg, UpdateMask: mask, LanguageCode: o.LanguageCode})
	},
	Delete: func(ctx context.Context, c *cx.PagesClient, name string, o Options) error {
		return c.DeletePage(ctx, &cxpb.DeletePageRequest{Name: name, Force: o.Force})
	},
}

// Versions are the versions of a flow.
var Versions = &Resource[*cx.VersionsClient, *cxpb.Version]{
	Kind:       "flow version",
	Collection: "versions",
	Parent:     Flows.As(startFlowFlag),
	NewClient:  cx.NewVersionsClient,
	List: func(ctx context.Context, c *cx.VersionsClient, parent string, _ Options) Iterator[*cxpb.Version] {
		return c.ListVersions(ctx, &cxpb.ListVersionsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.VersionsClient, name string, _ Options) (*cxpb.Version, error) {
		return c.GetVersion(ctx, &cxpb.GetVersionRequest{Name: name})
	},
}

// Intents live in an agent.
var Intents = &Resource[*cx.IntentsClient, *cxpb.Intent]{
	Kind:       "intent",
	Collection: "intents",
	Parent:     Agents,
	Localized:  true,
	NewClient:  cx.NewIntentsClient,
	List: func(ctx context.Context, c *cx.IntentsClient, parent string, o Options) Iterator[*cxpb.Intent] {
		return c.ListIntents(ctx, &cxpb.ListIntentsRequest{Parent: parent, LanguageCode: o.LanguageCode})
	},
	Get: func(ctx context.Context, c *cx.IntentsClient, name string, o Options) (*cxpb.Intent, error) {
		return c.GetIntent(ctx, &cxpb.GetIntentRequest{Name: name, LanguageCode: o.LanguageCode})
	},
}

// EntityTypes live in an agent.
var EntityTypes = &Resource[*cx.EntityTypesClient, *cxpb.EntityType]{
	Kind:       "entity type",
	Collection: "entityTypes",
	Parent:     Agents,
	Localized:  true,
	NewClient:  cx.NewEntityTypesClient,
	List: func(ctx context.Context, c *cx.EntityTypesClient, parent string, o Options) Iterator[*cxpb.EntityType] {
		return c.ListEntityTypes(ctx, &cxpb.ListEntityTypesRequest{Parent: parent, LanguageCode: o.LanguageCode})
	},
	Get: func(ctx context.Context, c *cx.EntityTypesClient, name string, o Options) (*cxpb.EntityType, error) {
		return c.GetEntityType(ctx, &cxpb.GetEntityTypeRequest{Name: name, LanguageCode: o.LanguageCode})
	},
}

// Environments live in an agent.
var Environments = &Resource[*cx.EnvironmentsClient, *cxpb.Environment]{
	Kind:       "environment",
	Collection: "environments",
	Parent:     Agents,
	Flag:       Flag{Name: FlagEnvironment, Shorthand: "", Usage: "Environment name", Required: true},
	NewClient:  cx.NewEnvironmentsClient,
	List: func(ctx context.Context, c *cx.EnvironmentsClient, parent string, _ Options) Iterator[*cxpb.Environment] {
		return c.ListEnvironments(ctx, &cxpb.ListEnvironmentsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.EnvironmentsClient, name string, _ Options) (*cxpb.Environment, error) {
		return c.GetEnvironment(ctx, &cxpb.GetEnvironmentRequest{Name: name})
	},
}

// Generators live in an agent.
var Generators = &Resource[*cx.GeneratorsClient, *cxpb.Generator]{
	Kind:       "generator",
	Collection: "generators",
	Parent:     Agents,
	Localized:  true,
	NewClient:  cx.NewGeneratorsClient,
	List: func(ctx context.Context, c *cx.GeneratorsClient, parent string, o Options) Iterator[*cxpb.Generator] {
		return c.ListGenerators(ctx, &cxpb.ListGeneratorsRequest{Parent: parent, LanguageCode: o.LanguageCode})
	},
	Get: func(ctx context.Context, c *cx.GeneratorsClient, name string, o Options) (*cxpb.Generator, error) {
		return c.GetGenerator(ctx, &cxpb.GetGeneratorRequest{Name: name, LanguageCode: o.LanguageCode})
	},
}

// Webhooks live in an agent.
var Webhooks = &Resource[*cx.WebhooksClient, *cxpb.Webhook]{
	Kind:       "webhook",
	Collection: "webhooks",
	Parent:     Agents,
	NewClient:  cx.NewWebhooksClient,
	List: func(ctx context.Context, c *cx.WebhooksClient, parent string, _ Options) Iterator[*cxpb.Webhook] {
		return c.ListWebhooks(ctx, &cxpb.ListWebhooksRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.WebhooksClient, name string, _ Options) (*cxpb.Webhook, error) {
		return c.GetWebhook(ctx, &cxpb.GetWebhookRequest{Name: name})
	},
}

// Changelogs record the changes made to an agent.
var Changelogs = &Resource[*cx.ChangelogsClient, *cxpb.Changelog]{
	Kind:       "changelog",
	Collection: "changelogs",
	Parent:     Agents,
	ByID:       true,
	NewClient:  cx.NewChangelogsClient,
	List: func(ctx context.Context, c *cx.ChangelogsClient, parent string, _ Options) Iterator[*cxpb.Changelog] {
		return c.ListChangelogs(ctx, &cxpb.ListChangelogsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.ChangelogsClient, name string, _ Options) (*cxpb.Changelog, error) {
		return c.GetChangelog(ctx, &cxpb.GetChangelogRequest{Name: name})
	},
}

// Conversations are the conversation history of an agent.
var Conversations = &Resource[*cx.ConversationHistoryClient, *cxpb.Conversation]{
	Kind:       "conversation",
	Collection: "conversations",
	Parent:     Agents,
	ByID:       true,
	NewClient:  cx.NewConversationHistoryClient,
	List: func(ctx context.Context, c *cx.ConversationHistoryClient, parent string, _ Options) Iterator[*cxpb.Conversation] {
		return c.ListConversations(ctx, &cxpb.ListConversationsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.ConversationHistoryClient, name string, _ Options) (*cxpb.Conversation, error) {
		return c.GetConversation(ctx, &cxpb.GetConversationRequest{Name: name})
	},
	Delete: func(ctx context.Context, c *cx.ConversationHistoryClient, name string, _ Options) error {
		return c.DeleteConversation(ctx, &cxpb.DeleteConversationRequest{Name: name})
	},
}

// Deployments are the flow version deployments of an environment.
var Deployments = &Resource[*cx.DeploymentsClient, *cxpb.Deployment]{
	Kind:       "deployment",
	Collection: "deployments",
	Parent:     Environments,
	ByID:       true,
	NewClient:  cx.NewDeploymentsClient,
	List: func(ctx context.Context, c *cx.DeploymentsClient, parent string, _ Options) Iterator[*cxpb.Deployment] {
		return c.ListDeployments(ctx, &cxpb.ListDeploymentsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.DeploymentsClient, name string, _ Options) (*cxpb.Deployment, error) {
		return c.GetDeployment(ctx, &cxpb.GetDeploymentRequest{Name: name})
	},
}

// Experiments live in an environment.
var Experiments = &Resource[*cx.ExperimentsClient, *cxpb.Experiment]{
	Kind:       "experiment",
	Collection: "experiments",
	Parent:     Environments,
	NewClient:  cx.NewExperimentsClient,
	List: func(ctx context.Context, c *cx.ExperimentsClient, parent string, _ Options) Iterator[*cxpb.Experiment] {
		return c.ListExperiments(ctx, &cxpb.ListExperimentsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.ExperimentsClient, name string, _ Options) (*cxpb.Experiment, error) {
		return c.GetExperiment(ctx, &cxpb.GetExperimentRequest{Name: name})
	},
	Create: func(ctx context.Context, c *cx.ExperimentsClient, parent string, msg *cxpb.Experiment, _ Options) (*cxpb.Experiment, error) {
		return c.CreateExperiment(ctx, &cxpb.CreateExperimentRequest{Parent: parent, Experiment: msg})
	},
	Update: func(ctx context.Context, c *cx.ExperimentsClient, msg *cxpb.Experiment, mask *fieldmaskpb.FieldMask, _ Options) (*cxpb.Experiment, error) {
		return c.UpdateExperiment(ctx, &cxpb.UpdateExperimentRequest{Experiment: msg, UpdateMask: mask})
	},
	Delete: func(ctx context.Context, c *cx.ExperimentsClient, name string, _ Options) error {
		return c.DeleteExperiment(ctx, &cxpb.DeleteExperimentRequest{Name: name})
	},
}

// ContinuousTestResults are the results of the continuous tests of an environment.
var ContinuousTestResults = &Resource[*cx.EnvironmentsClient, *cxpb.ContinuousTestResult]{
	Kind:       "continuous test result",
	Collection: "continuousTestResults",
	Parent:     Environments,
	ByID:       true,
	NewClient:  cx.NewEnvironmentsClient,
	List: func(ctx context.Context, c *cx.EnvironmentsClient, parent string, _ Options) Iterator[*cxpb.ContinuousTestResult] {
		return c.ListContinuousTestResults(ctx, &cxpb.ListContinuousTestResultsRequest{Parent: parent})
	},
}

// Playbooks live in an agent.
var Playbooks = &Resource[*cx.PlaybooksClient, *cxpb.Playbook]{
	Kind:       "playbook",
	Collection: "playbooks",
	Parent:     Agents,
	Flag:       Flag{Name: FlagPlaybook, Shorthand: "", Usage: "Playbook name", Required: true},
	NewClient:  cx.NewPlaybooksClient,
	List: func(ctx context.Context, c *cx.PlaybooksClient, parent string, _ Options) Iterator[*cxpb.Playbook] {
		return c.ListPlaybooks(ctx, &cxpb.ListPlaybooksRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.PlaybooksClient, name string, _ Options) (*cxpb.Playbook, error) {
		return c.GetPlaybook(ctx, &cxpb.GetPlaybookRequest{Name: name})
	},
	Create: func(ctx context.Context, c *cx.PlaybooksClient, parent string, msg *cxpb.Playbook, _ Options) (*cxpb.Playbook, error) {
		return c.CreatePlaybook(ctx, &cxpb.CreatePlaybookRequest{Parent: parent, Playbook: msg})
	},
	Update: func(ctx context.Context, c *cx.PlaybooksClient, msg *cxpb.Playbook, mask *fieldmaskpb.FieldMask, _ Options) (*cxpb.Playbook, error) {
		return c.UpdatePlaybook(ctx, &cxpb.UpdatePlaybookRequest{Playbook: msg, UpdateMask: mask})
	},
	Delete: func(ctx context.Context, c *cx.PlaybooksClient, name string, _ Options) error {
		return c.DeletePlaybook(ctx, &cxpb.DeletePlaybookRequest{Name: name})
	},
}

// PlaybookVersions are the versions of a playbook.
var PlaybookVersions = &Resource[*cx.PlaybooksClient, *cxpb.PlaybookVersion]{
	Kind:       "playbook version",
	Collection: "versions",
	Parent:     Playbooks,
	ByID:       true,
	NewClient:  cx.NewPlaybooksClient,
	List: func(ctx context.Context, c *cx.PlaybooksClient, parent string, _ Options) Iterator[*cxpb.PlaybookVersion] {
		return c.ListPlaybookVersions(ctx, &cxpb.ListPlaybookVersionsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.PlaybooksClient, name string, _ Options) (*cxpb.PlaybookVersion, error) {
		return c.GetPlaybookVersion(ctx, &cxpb.GetPlaybookVersionRequest{Name: name})
	},
	Create: func(ctx context.Context, c *cx.PlaybooksClient, parent string, msg *cxpb.PlaybookVersion, _ Options) (*cxpb.PlaybookVersion, error) {
		return c.CreatePlaybookVersion(ctx, &cxpb.CreatePlaybookVersionRequest{Parent: parent, PlaybookVersion: msg})
	},
	Delete: func(ctx context.Context, c *cx.PlaybooksClient, name string, _ Options) error {
		return c.DeletePlaybookVersion(ctx, &cxpb.DeletePlaybookVersionRequest{Name: name})
	},
}

// Examples live in a playbook.
var Examples = &Resource[*cx.ExamplesClient, *cxpb.Example]{
	Kind:       "example",
	Collection: "examples",
	Parent:     Playbooks,
	NewClient:  cx.NewExamplesClient,
	List: func(ctx context.Context, c *cx.ExamplesClient, parent string, _ Options) Iterator[*cxpb.Example] {
		return c.ListExamples(ctx, &cxpb.ListExamplesRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.ExamplesClient, name string, _ Options) (*cxpb.Example, error) {
		return c.GetExample(ctx, &cxpb.GetExampleRequest{Name: name})
	},
	Create: func(ctx context.Context, c *cx.ExamplesClient, parent string, msg *cxpb.Example, _ Options) (*cxpb.Example, error) {
		return c.CreateExample(ctx, &cxpb.CreateExampleRequest{Parent: parent, Example: msg})
	},
	Update: func(ctx context.Context, c *cx.ExamplesClient, msg *cxpb.Example, mask *fieldmaskpb.FieldMask, _ Options) (*cxpb.Example, error) {
		return c.UpdateExample(ctx, &cxpb.UpdateExampleRequest{Example: msg, UpdateMask: mask})
	},
	Delete: func(ctx context.Context, c *cx.ExamplesClient, name string, _ Options) error {
		return c.DeleteExample(ctx, &cxpb.DeleteExampleRequest{Name: name})
	},
}

// SecuritySettings live in a project location.
var SecuritySettings = &Resource[*cx.SecuritySettingsClient, *cxpb.SecuritySettings]{
	Kind:       "security settings",
	Collection: "securitySettings",
	Parent:     Location,
	NewClient:  cx.NewSecuritySettingsClient,
	List: func(ctx context.Context, c *cx.SecuritySettingsClient, parent string, _ Options) Iterator[*cxpb.SecuritySettings] {
		return c.ListSecuritySettings(ctx, &cxpb.ListSecuritySettingsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.SecuritySettingsClient, name string, _ Options) (*cxpb.SecuritySettings, error) {
		return c.GetSecuritySettings(ctx, &cxpb.GetSecuritySettingsRequest{Name: name})
	},
	Create: func(ctx context.Context, c *cx.SecuritySettingsClient, parent string, msg *cxpb.SecuritySettings, _ Options) (*cxpb.SecuritySettings, error) {
		return c.CreateSecuritySettings(ctx, &cxpb.CreateSecuritySettingsRequest{Parent: parent, SecuritySettings: msg})
	},
	Update: func(ctx context.Context, c *cx.SecuritySettingsClient, msg *cxpb.SecuritySettings, mask *fieldmaskpb.FieldMask, _ Options) (*cxpb.SecuritySettings, error) {
		return c.UpdateSecuritySettings(ctx, &cxpb.UpdateSecuritySettingsRequest{SecuritySettings: msg, UpdateMask: mask})
	},
	Delete: func(ctx context.Context, c *cx.SecuritySettingsClient, name string, _ Options) error {
		return c.DeleteSecuritySettings(ctx, &cxpb.DeleteSecuritySettingsRequest{Name: name})
	},
}

// SessionEntityTypes live in a session.
var SessionEntityTypes = &Resource[*cx.SessionEntityTypesClient, *cxpb.SessionEntityType]{
	Kind:       "session entity type",
	Collection: "entityTypes",
	Parent:     Session,
	ByID:       true,
	NewClient:  cx.NewSessionEntityTypesClient,
	List: func(ctx context.Context, c *cx.SessionEntityTypesClient, parent string, _ Options) Iterator[*cxpb.SessionEntityType] {
		return c.ListSessionEntityTypes(ctx, &cxpb.ListSessionEntityTypesRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.SessionEntityTypesClient, name string, _ Options) (*cxpb.SessionEntityType, error) {
		return c.GetSessionEntityType(ctx, &cxpb.GetSessionEntityTypeRequest{Name: name})
	},
	Create: func(ctx context.Context, c *cx.SessionEntityTypesClient, parent string, msg *cxpb.SessionEntityType, _ Options) (*cxpb.SessionEntityType, error) {
		return c.CreateSessionEntityType(ctx, &cxpb.CreateSessionEntityTypeRequest{Parent: parent, SessionEntityType: msg})
	},
	Update: func(ctx context.Context, c *cx.SessionEntityTypesClient, msg *cxpb.SessionEntityType, mask *fieldmaskpb.FieldMask, _ Options) (*cxpb.SessionEntityType, error) {
		return c.UpdateSessionEntityType(ctx, &cxpb.UpdateSessionEntityTypeRequest{SessionEntityType: msg, UpdateMask: mask})
	},
	Delete: func(ctx context.Context, c *cx.SessionEntityTypesClient, name string, _ Options) error {
		return c.DeleteSessionEntityType(ctx, &cxpb.DeleteSessionEntityTypeRequest{Name: name})
	},
}

// TestCases live in an agent.
var TestCases = &Resource[*cx.TestCasesClient, *cxpb.TestCase]{
	Kind:       "test case",
	Collection: "testCases",
	Parent:     Agents,
	Flag:       Flag{Name: FlagTestCase, Shorthand: "", Usage: "Test case name", Required: true},
	NewClient:  cx.NewTestCasesClient,
	List: func(ctx context.Context, c *cx.TestCasesClient, parent string, _ Options) Iterator[*cxpb.TestCase] {
		return c.ListTestCases(ctx, &cxpb.ListTestCasesRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.TestCasesClient, name string, _ Options) (*cxpb.TestCase, error) {
		return c.GetTestCase(ctx, &cxpb.GetTestCaseRequest{Name: name})
	},
	Create: func(ctx context.Context, c *cx.TestCasesClient, parent string, msg *cxpb.TestCase, _ Options) (*cxpb.TestCase, error) {
		return c.CreateTestCase(ctx, &cxpb.CreateTestCaseRequest{Parent: parent, TestCase: msg})
	},
	Update: func(ctx context.Context, c *cx.TestCasesClient, msg *cxpb.TestCase, mask *fieldmaskpb.FieldMask, _ Options) (*cxpb.TestCase, error) {
		return c.UpdateTestCase(ctx, &cxpb.UpdateTestCaseRequest{TestCase: msg, UpdateMask: mask})
	},
	// Test cases are only deleted in batches.
	Delete: func(ctx context.Context, c *cx.TestCasesClient, name string, _ Options) error {
		return c.BatchDeleteTestCases(ctx, &cxpb.BatchDeleteTestCasesRequest{
			Parent: path.Dir(path.Dir(name)),
			Names:  []string{name},
		})
	},
}

// TestCaseResults are the results of the runs of a test case.
var TestCaseResults = &Resource[*cx.TestCasesClient, *cxpb.TestCaseResult]{
	Kind:       "test case result",
	Collection: "results",
	Parent:     TestCases,
	ByID:       true,
	NewClient:  cx.NewTestCasesClient,
	List: func(ctx context.Context, c *cx.TestCasesClient, parent string, _ Options) Iterator[*cxpb.TestCaseResult] {
		return c.ListTestCaseResults(ctx, &cxpb.ListTestCaseResultsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.TestCasesClient, name string, _ Options) (*cxpb.TestCaseResult, error) {
		return c.GetTestCaseResult(ctx, &cxpb.GetTestCaseResultRequest{Name: name})
	},
}

// Tools live in an agent.
var Tools = &Resource[*cx.ToolsClient, *cxpb.Tool]{
	Kind:       "tool",
	Collection: "tools",
	Parent:     Agents,
	Flag:       Flag{Name: FlagTool, Shorthand: "", Usage: "Tool name", Required: true},
	Forceable:  true,
	NewClient:  cx.NewToolsClient,
	List: func(ctx context.Context, c *cx.ToolsClient, parent string, _ Options) Iterator[*cxpb.Tool] {
		return c.ListTools(ctx, &cxpb.ListToolsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.ToolsClient, name string, _ Options) (*cxpb.Tool, error) {
		return c.GetTool(ctx, &cxpb.GetToolRequest{Name: name})
	},
	Create: func(ctx context.Context, c *cx.ToolsClient, parent string, msg *cxpb.Tool, _ Options) (*cxpb.Tool, error) {
		return c.CreateTool(ctx, &cxpb.CreateToolRequest{Parent: parent, Tool: msg})
	},
	Update: func(ctx context.Context, c *cx.ToolsClient, msg *cxpb.Tool, mask *fieldmaskpb.FieldMask, _ Options) (*cxpb.Tool, error) {
		return c.UpdateTool(ctx, &cxpb.UpdateToolRequest{Tool: msg, UpdateMask: mask})
	},
	Delete: func(ctx context.Context, c *cx.ToolsClient, name string, o Options) error {
		return c.DeleteTool(ctx, &cxpb.DeleteToolRequest{Name: name, Force: o.Force})
	},
}

// ToolVersions are the versions of a tool.
var ToolVersions = &Resource[*cx.ToolsClient, *cxpb.ToolVersion]{
	Kind:       "tool version",
	Collection: "versions",
	Parent:     Tools,
	Forceable:  true,
	NewClient:  cx.NewToolsClient,
	List: func(ctx context.Context, c *cx.ToolsClient, parent string, _ Options) Iterator[*cxpb.ToolVersion] {
		return c.ListToolVersions(ctx, &cxpb.ListToolVersionsRequest{Parent: parent})
	},
	Get: func(ctx context.Context, c *cx.ToolsClient, name string, _ Options) (*cxpb.ToolVersion, error) {
		return c.GetToolVersion(ctx, &cxpb.GetToolVersionRequest{Name: name})
	},
	Create: func(ctx context.Context, c *cx.ToolsClient, parent string, msg *cxpb.ToolVersion, _ Options) (*cxpb.ToolVersion, error) {
		return c.CreateToolVersion(ctx, &cxpb.CreateToolVersionRequest{Parent: parent, ToolVersion: msg})
	},
	Delete: func(ctx context.Context, c *cx.ToolsClient, name string, o Options) error {
		return c.DeleteToolVersion(ctx, &cxpb.DeleteToolVersionRequest{Name: name, Force: o.Force})
	},
}

// TransitionRouteGroups live in an agent or, when a flow is given, in that flow.
var TransitionRouteGroups = &Resource[*cx.TransitionRouteGroupsClient, *cxpb.TransitionRouteGroup]{
	Kind:       "transition route group",
	Collection: "transitionRouteGroups",
	Parent:     Either(Flows),
	Localized:  true,
	Forceable:  true,
	NewClient:  cx.NewTransitionRouteGroupsClient,
	List: func(ctx context.Context, c *cx.TransitionRouteGroupsClient, parent string, o Options) Iterator[*cxpb.TransitionRouteGroup] {
		return c.ListTransitionRouteGroups(ctx, &cxpb.ListTransitionRouteGroupsRequest{Parent: parent, LanguageCode: o.LanguageCode})
	},
	Get: func(ctx context.Context, c *cx.TransitionRouteGroupsClient, name string, o Options) (*cxpb.TransitionRouteGroup, error) {
		return c.GetTransitionRouteGroup(ctx, &cxpb.GetTransitionRouteGroupRequest{Name: name, LanguageCode: o.LanguageCode})
	},
	Create: func(ctx context.Context, c *cx.TransitionRouteGroupsClient, parent string, msg *cxpb.TransitionRouteGroup, o Options) (*cxpb.TransitionRouteGroup, error) {
		return c.CreateTransitionRouteGroup(ctx, &cxpb.CreateTransitionRouteGroupRequest{Parent: parent, TransitionRouteGroup: msg, LanguageCode: o.LanguageCode})
	},
	Update: func(ctx context.Context, c *cx.TransitionRouteGroupsClient, msg *cxpb.TransitionRouteGroup, mask *fieldmaskpb.FieldMask, o Options) (*cxpb.TransitionRouteGroup, error) {
		return c.UpdateTransitionRouteGroup(ctx, &cxpb.UpdateTransitionRouteGroupRequest{TransitionRouteGroup: msg, UpdateMask: mask, LanguageCode: o.LanguageCode})
	},
	Delete: func(ctx context.Context, c *cx.TransitionRouteGroupsClient, name string, o Options) error {
		return c.DeleteTransitionRouteGroup(ctx, &cxpb.DeleteTransitionRouteGroupRequest{Name: name, Force: o.Force})
	},
}

// Locations are the locations Dialogflow CX is available in for a project.
var Locations = &Resource[*cx.AgentsClient, *locationpb.Location]{
	Kind:       "location",
	Collection: "locations",
	Parent:     Project,
	ByID:       true,
	NewClient:  cx.NewAgentsClient,
	List: func(ctx context.Context, c *cx.AgentsClient, parent string, _ Options) Iterator[*locationpb.Location] {
		return c.ListLocations(ctx, &locationpb.ListLocationsRequest{Name: parent})
	},
	Get: func(ctx context.Context, c *cx.AgentsClient, name string, _ Options) (*locationpb.Location, error) {
		return c.GetLocation(ctx, &locationpb.GetLocationRequest{Name: name})
	},
}

// Operations are the long-running operations of a project location.
var Operations = &Resource[*cx.AgentsClient, *longrunningpb.Operation]{
	Kind:       "operation",
	Collection: "operations",
	Parent:     Location,
	ByID:       true,
	NewClient:  cx.NewAgentsClient,
	List: func(ctx context.Context, c *cx.AgentsClient, parent string, _ Options) Iterator[*longrunningpb.Operation] {
		return c.ListOperations(ctx, &longrunningpb.ListOperationsRequest{Name: parent})
	},
	Get: func(ctx context.Context, c *cx.AgentsClient, name string, _ Options) (*longrunningpb.Operation, error) {
		return c.GetOperation(ctx, &longrunningpb.GetOperationRequest{Name: name})
	},
}

// CancelOperation cancels a long-running operation.
func CancelOperation(ctx context.Context, v Values, operation string) error {
	_, err := WithResource(ctx, Operations, v, operation, func(c *cx.AgentsClient, name string) (struct{}, error) {
		return struct{}{}, c.CancelOperation(ctx, &longrunningpb.CancelOperationRequest{Name: name})
	})
	return err
}
