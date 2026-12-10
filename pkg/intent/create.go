// Package intent implements the actions of the cxcli intent commands that are
// driven by flags.
package intent

import (
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// Create creates an intent.
func Create(intentName, description, locationID, projectID, agentName, localeID string, trainingPhrases []string) error {
	agentClient, err := cxpkg.CreateAgentRESTClient(locationID)
	if err != nil {
		return err
	}
	defer agentClient.Close()

	intentClient, err := cxpkg.CreateIntentRESTClient(locationID)
	if err != nil {
		return err
	}
	defer intentClient.Close()

	entityTypeClient, err := cxpkg.CreateEntityTypeRESTClient(locationID)
	if err != nil {
		return err
	}
	defer entityTypeClient.Close()

	agent, err := cxpkg.GetAgentIDByName(agentClient, agentName, projectID, locationID)
	if err != nil {
		return err
	}

	intent, err := cxpkg.CreateIntent(intentClient, agent, intentName, description, localeID, trainingPhrases, entityTypeClient)
	if err != nil {
		return err
	}

	global.Log.Infof("Intent created with id: %v\n", intent.GetName())

	return nil
}
