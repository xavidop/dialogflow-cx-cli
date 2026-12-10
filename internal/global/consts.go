// Package global holds the values shared by all the commands.
package global

// The GitHub repository that is checked for new releases of cxcli.
const (
	RepoOwner string = "xavidop"
	RepoName  string = "dialogflow-cx-cli"
)

var (
	// AgentExportFormats are the formats an agent can be exported in.
	AgentExportFormats = []string{"json", "blob"}
	// AgentExportOutputFile are the file extensions an exported agent can have.
	AgentExportOutputFile = []string{".blob", ".zip"}
)
