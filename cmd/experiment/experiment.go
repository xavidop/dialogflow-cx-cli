// Package experiment defines the cxcli experiment commands.
package experiment

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// experimentCmd represents the experiment root command
var experimentCmd = cmdutils.NewGroupCmd("experiment", "Actions on experiment commands", "experiments", "exp")

func init() {
	cmdutils.AddResourceCommands(experimentCmd, cxpkg.Experiments)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(experimentCmd)
}
