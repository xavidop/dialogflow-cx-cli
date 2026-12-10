// Package entitytype implements the actions of the cxcli entity-type commands that are
// driven by flags.
package entitytype

import (
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// Create creates an entity type.
func Create(entityTypeName, locationID, projectID, agentName, localeID string, entities []string, redacted string) error {
	agentClient, err := cxpkg.CreateAgentRESTClient(locationID)
	if err != nil {
		return err
	}
	defer agentClient.Close()

	entityTypeClient, err := cxpkg.CreateEntityTypeRESTClient(locationID)
	if err != nil {
		return err
	}
	defer entityTypeClient.Close()

	agent, err := cxpkg.GetAgentIDByName(agentClient, agentName, projectID, locationID)
	if err != nil {
		return err
	}

	entityType, err := cxpkg.CreateEntityType(entityTypeClient, agent, entityTypeName, localeID, entities, redacted)
	if err != nil {
		return err
	}

	global.Log.Infof("Entity Type created with id: %v\n", entityType.GetName())

	return nil
}
