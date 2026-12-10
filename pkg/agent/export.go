package agent

import (
	"os"

	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// Export exports an agent to the output file in the given format.
func Export(locationID, projectID, agentName, output, exportFormat string) error {
	agentClient, err := cxpkg.CreateAgentGRPCClient(locationID)
	if err != nil {
		return err
	}
	defer agentClient.Close()

	agent, err := cxpkg.GetAgentIDByName(agentClient, agentName, projectID, locationID)
	if err != nil {
		return err
	}

	responseData, err := cxpkg.ExportAgentByID(agentClient, agent.GetName(), exportFormat)
	if err != nil {
		return err
	}

	err = os.WriteFile(output, responseData.GetAgentContent(), 0o644)
	if err != nil {
		return err
	}
	global.Log.Infof("Agent exported to file: %v\n", output)

	return nil
}
