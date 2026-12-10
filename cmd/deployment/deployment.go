// Package deployment defines the cxcli deployment commands.
package deployment

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// deploymentCmd represents the deployment root command
var deploymentCmd = cmdutils.NewGroupCmd("deployment", "Actions on deployment commands", "deployments", "dep")

func init() {
	cmdutils.AddResourceCommands(deploymentCmd, cxpkg.Deployments)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(deploymentCmd)
}
