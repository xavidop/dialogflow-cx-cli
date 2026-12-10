package entitytype

import (
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// Update updates an entity type.
func Update(entityTypeName, locationID, projectID, agentName, localeID string, entities []string, redacted string) error {
	agentClient, err := cxpkg.CreateAgentRESTClient(locationID)
	if err != nil {
		return err
	}
	defer agentClient.Close()

	entityTypeClient, err := cxpkg.CreateEntityTypeGRPCClient(locationID)
	if err != nil {
		return err
	}
	defer entityTypeClient.Close()

	agent, err := cxpkg.GetAgentIDByName(agentClient, agentName, projectID, locationID)
	if err != nil {
		return err
	}

	_, err = cxpkg.UpdateEntityType(entityTypeClient, agent, entityTypeName, localeID, entities, redacted)
	if err != nil {
		return err
	}

	global.Log.Infof("Entity Type updated")

	return nil
}
