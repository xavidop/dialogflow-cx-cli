package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// apiCommands maps every operation of the Dialogflow CX API to the command
// that calls it. A new operation of the API needs a command and a line here.
var apiCommands = map[string]string{
	// Agents
	"ListAgents":               "agent list",
	"GetAgent":                 "agent get",
	"CreateAgent":              "agent create",
	"UpdateAgent":              "agent update",
	"DeleteAgent":              "agent delete",
	"ExportAgent":              "agent export",
	"RestoreAgent":             "agent restore",
	"ValidateAgent":            "agent validate",
	"GetAgentValidationResult": "agent validation-result",
	"GetGenerativeSettings":    "agent generative-settings get",
	"UpdateGenerativeSettings": "agent generative-settings update",
	// Changelogs
	"ListChangelogs": "changelog list",
	"GetChangelog":   "changelog get",
	// Conversation history
	"ListConversations":  "conversation list",
	"GetConversation":    "conversation get",
	"DeleteConversation": "conversation delete",
	// Deployments
	"ListDeployments": "deployment list",
	"GetDeployment":   "deployment get",
	// Entity types
	"ListEntityTypes":   "entity-type list",
	"GetEntityType":     "entity-type get",
	"CreateEntityType":  "entity-type create",
	"UpdateEntityType":  "entity-type update",
	"DeleteEntityType":  "entity-type delete",
	"ExportEntityTypes": "entity-type export",
	"ImportEntityTypes": "entity-type import",
	// Environments
	"ListEnvironments":          "environment list",
	"GetEnvironment":            "environment get",
	"CreateEnvironment":         "environment create",
	"UpdateEnvironment":         "environment update",
	"DeleteEnvironment":         "environment delete",
	"LookupEnvironmentHistory":  "environment history",
	"RunContinuousTest":         "environment execute-cicd",
	"ListContinuousTestResults": "continuous-test-result list",
	"DeployFlow":                "environment deploy-flow",
	// Examples
	"ListExamples":  "example list",
	"GetExample":    "example get",
	"CreateExample": "example create",
	"UpdateExample": "example update",
	"DeleteExample": "example delete",
	// Experiments
	"ListExperiments":  "experiment list",
	"GetExperiment":    "experiment get",
	"CreateExperiment": "experiment create",
	"UpdateExperiment": "experiment update",
	"DeleteExperiment": "experiment delete",
	"StartExperiment":  "experiment start",
	"StopExperiment":   "experiment stop",
	// Flows
	"ListFlows":               "flow list",
	"GetFlow":                 "flow get",
	"CreateFlow":              "flow create",
	"UpdateFlow":              "flow update",
	"DeleteFlow":              "flow delete",
	"TrainFlow":               "flow train",
	"ValidateFlow":            "flow validate",
	"GetFlowValidationResult": "flow validation-result",
	"ImportFlow":              "flow import",
	"ExportFlow":              "flow export",
	// Generators
	"ListGenerators":  "generator list",
	"GetGenerator":    "generator get",
	"CreateGenerator": "generator create",
	"UpdateGenerator": "generator update",
	"DeleteGenerator": "generator delete",
	// Intents
	"ListIntents":   "intent list",
	"GetIntent":     "intent get",
	"CreateIntent":  "intent create",
	"UpdateIntent":  "intent update",
	"DeleteIntent":  "intent delete",
	"ImportIntents": "intent import",
	"ExportIntents": "intent export",
	// Pages
	"ListPages":  "page list",
	"GetPage":    "page get",
	"CreatePage": "page create",
	"UpdatePage": "page update",
	"DeletePage": "page delete",
	// Playbooks
	"ListPlaybooks":          "playbook list",
	"GetPlaybook":            "playbook get",
	"CreatePlaybook":         "playbook create",
	"UpdatePlaybook":         "playbook update",
	"DeletePlaybook":         "playbook delete",
	"ExportPlaybook":         "playbook export",
	"ImportPlaybook":         "playbook import",
	"ListPlaybookVersions":   "playbook-version list",
	"GetPlaybookVersion":     "playbook-version get",
	"CreatePlaybookVersion":  "playbook-version create",
	"DeletePlaybookVersion":  "playbook-version delete",
	"RestorePlaybookVersion": "playbook-version restore",
	// Security settings
	"ListSecuritySettings":   "security-settings list",
	"GetSecuritySettings":    "security-settings get",
	"CreateSecuritySettings": "security-settings create",
	"UpdateSecuritySettings": "security-settings update",
	"DeleteSecuritySettings": "security-settings delete",
	// Session entity types
	"ListSessionEntityTypes":  "session-entity-type list",
	"GetSessionEntityType":    "session-entity-type get",
	"CreateSessionEntityType": "session-entity-type create",
	"UpdateSessionEntityType": "session-entity-type update",
	"DeleteSessionEntityType": "session-entity-type delete",
	// Sessions
	"DetectIntent":                "session detect-intent",
	"ServerStreamingDetectIntent": "session detect-intent",
	"StreamingDetectIntent":       "session detect-intent",
	"MatchIntent":                 "session match-intent",
	"FulfillIntent":               "session fulfill-intent",
	"SubmitAnswerFeedback":        "session submit-answer-feedback",
	// Test cases
	"ListTestCases":        "test-case list",
	"GetTestCase":          "test-case get",
	"CreateTestCase":       "test-case create",
	"UpdateTestCase":       "test-case update",
	"BatchDeleteTestCases": "test-case delete",
	"RunTestCase":          "test-case run",
	"BatchRunTestCases":    "test-case batch-run",
	"CalculateCoverage":    "test-case coverage",
	"ImportTestCases":      "test-case import",
	"ExportTestCases":      "test-case export",
	"ListTestCaseResults":  "test-case-result list",
	"GetTestCaseResult":    "test-case-result get",
	// Tools
	"ListTools":          "tool list",
	"GetTool":            "tool get",
	"CreateTool":         "tool create",
	"UpdateTool":         "tool update",
	"DeleteTool":         "tool delete",
	"ExportTools":        "tool export",
	"ListToolVersions":   "tool-version list",
	"GetToolVersion":     "tool-version get",
	"CreateToolVersion":  "tool-version create",
	"DeleteToolVersion":  "tool-version delete",
	"RestoreToolVersion": "tool-version restore",
	// Transition route groups
	"ListTransitionRouteGroups":  "transition-route-group list",
	"GetTransitionRouteGroup":    "transition-route-group get",
	"CreateTransitionRouteGroup": "transition-route-group create",
	"UpdateTransitionRouteGroup": "transition-route-group update",
	"DeleteTransitionRouteGroup": "transition-route-group delete",
	// Flow versions
	"ListVersions":    "flow-version list",
	"GetVersion":      "flow-version get",
	"CreateVersion":   "flow-version create",
	"UpdateVersion":   "flow-version update",
	"DeleteVersion":   "flow-version delete",
	"LoadVersion":     "flow-version load",
	"CompareVersions": "flow-version compare",
	// Webhooks
	"ListWebhooks":  "webhook list",
	"GetWebhook":    "webhook get",
	"CreateWebhook": "webhook create",
	"UpdateWebhook": "webhook update",
	"DeleteWebhook": "webhook delete",
	// Locations and long-running operations
	"ListLocations":   "location list",
	"GetLocation":     "location get",
	"ListOperations":  "operation list",
	"GetOperation":    "operation get",
	"CancelOperation": "operation cancel",
}

// find returns the command a path such as "page list" names.
func find(t *testing.T, path string) *cobra.Command {
	t.Helper()
	command, rest, err := rootCmd.Find(strings.Fields(path))
	if err != nil || len(rest) != 0 || command.CommandPath() != "cxcli "+path {
		t.Fatalf("command %q not found", path)
	}
	return command
}

func TestEveryAPIOperationHasACommand(t *testing.T) {
	for operation, path := range apiCommands {
		command := find(t, path)
		if !command.Runnable() {
			t.Errorf("%s: command %q does not run anything", operation, path)
		}
	}
}

// walk calls fn with every command of the tree.
func walk(command *cobra.Command, fn func(*cobra.Command)) {
	fn(command)
	for _, child := range command.Commands() {
		walk(child, fn)
	}
}

func TestCommandTree(t *testing.T) {
	walk(rootCmd, func(command *cobra.Command) {
		if command.Short == "" {
			t.Errorf("%q has no short description", command.CommandPath())
		}

		// Two sibling commands cannot answer to the same name.
		names := map[string]string{}
		for _, child := range command.Commands() {
			for _, name := range append([]string{child.Name()}, child.Aliases...) {
				if other, taken := names[name]; taken && other != child.Name() {
					t.Errorf("%q: the name %q is used by %q and %q", command.CommandPath(), name, other, child.Name())
				}
				names[name] = child.Name()
			}
		}
	})
}

// requiredFlags returns the names of the required flags of a command.
func requiredFlags(command *cobra.Command) map[string]bool {
	required := map[string]bool{}
	command.Flags().VisitAll(func(flag *pflag.Flag) {
		if _, ok := flag.Annotations[cobra.BashCompOneRequiredFlag]; ok {
			required[flag.Name] = true
		}
	})
	return required
}

func TestResourceCommandFlags(t *testing.T) {
	tests := []struct {
		path     string
		required []string
		optional []string
	}{
		{path: "agent list", required: []string{"project-id", "location-id"}},
		{path: "page list", required: []string{"project-id", "location-id", "agent-name", "flow-name"}, optional: []string{"locale"}},
		{path: "page create", required: []string{"flow-name", "file"}, optional: []string{"locale"}},
		{path: "page update", required: []string{"flow-name", "file"}, optional: []string{"update-mask", "locale"}},
		{path: "page delete", required: []string{"flow-name"}, optional: []string{"force"}},
		{path: "flow-version list", required: []string{"agent-name", "start-flow"}},
		{path: "transition-route-group list", required: []string{"agent-name"}, optional: []string{"flow-name"}},
		{path: "experiment start", required: []string{"agent-name", "environment"}},
		{path: "example list", required: []string{"agent-name", "playbook-name"}},
		{path: "tool-version list", required: []string{"agent-name", "tool-name"}},
		{path: "test-case-result list", required: []string{"agent-name", "test-case"}},
		{path: "session-entity-type list", required: []string{"agent-name", "session-id"}, optional: []string{"environment"}},
		{path: "session detect-intent", required: []string{"agent-name"}, optional: []string{"session-id", "environment", "text", "audio", "stream"}},
		{path: "session submit-answer-feedback", required: []string{"session-id", "response-id", "rating"}},
		{path: "security-settings list", required: []string{"project-id", "location-id"}},
		{path: "location list", required: []string{"project-id"}, optional: []string{"location-id"}},
		{path: "environment deploy-flow", required: []string{"agent-name", "start-flow", "flow-version"}},
		{path: "test-case run", required: []string{"agent-name"}, optional: []string{"environment"}},
		{path: "intent export", required: []string{"agent-name"}, optional: []string{"output-file", "uri", "export-format"}},
		{path: "intent import", required: []string{"agent-name"}, optional: []string{"input", "uri", "merge-option"}},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			command := find(t, test.path)
			required := requiredFlags(command)

			for _, name := range test.required {
				if command.Flags().Lookup(name) == nil {
					t.Errorf("flag --%s is missing", name)
				} else if !required[name] {
					t.Errorf("flag --%s is not required", name)
				}
			}
			for _, name := range test.optional {
				if command.Flags().Lookup(name) == nil {
					t.Errorf("flag --%s is missing", name)
				} else if required[name] {
					t.Errorf("flag --%s is required", name)
				}
			}
		})
	}
}

func TestResourceCommandsNotOfferedByTheAPI(t *testing.T) {
	// The API has no call to create a changelog or to update a tool version.
	for _, path := range []string{"changelog create", "changelog delete", "tool-version update", "deployment delete", "location create"} {
		parts := strings.Fields(path)
		group := find(t, parts[0])
		for _, child := range group.Commands() {
			if child.Name() == parts[1] {
				t.Errorf("command %q exists but the API has no such operation", path)
			}
		}
	}
}
