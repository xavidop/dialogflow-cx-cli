// Package operation defines the cxcli operation commands.
package operation

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// operationCmd represents the operation root command
var operationCmd = cmdutils.NewGroupCmd("operation", "Actions on operation commands", "operations", "op")

func init() {
	cmdutils.AddResourceCommands(operationCmd, cxpkg.Operations)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(operationCmd)
}
