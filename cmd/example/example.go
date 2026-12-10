// Package example defines the cxcli example commands.
package example

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// exampleCmd represents the example root command
var exampleCmd = cmdutils.NewGroupCmd("example", "Actions on example commands", "examples", "ex")

func init() {
	cmdutils.AddResourceCommands(exampleCmd, cxpkg.Examples)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(exampleCmd)
}
