// Package flow implements the actions of the cxcli flow commands that are
// driven by flags.
package flow

import (
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// Create creates a flow.
func Create(flowName, description, locationID, projectID, agentName, localeID, nluClassificationThreshold, nluModelType, nluModelTrainingMode string) error {
	agentClient, err := cxpkg.CreateAgentRESTClient(locationID)
	if err != nil {
		return err
	}
	defer agentClient.Close()

	flowClient, err := cxpkg.CreateFlowRESTClient(locationID)
	if err != nil {
		return err
	}
	defer flowClient.Close()

	agent, err := cxpkg.GetAgentIDByName(agentClient, agentName, projectID, locationID)
	if err != nil {
		return err
	}

	flow, err := cxpkg.CreateFlow(flowClient, agent, flowName, description, localeID, nluClassificationThreshold, nluModelType, nluModelTrainingMode)
	if err != nil {
		return err
	}

	global.Log.Infof("Flow created with id: %v\n", flow.GetName())

	return nil
}
