// Package tool defines the cxcli tool commands.
package tool

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// toolCmd represents the tool root command
var toolCmd = cmdutils.NewGroupCmd("tool", "Actions on tool commands", "tools", "t")

func init() {
	cmdutils.AddResourceCommands(toolCmd, cxpkg.Tools)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(toolCmd)
}
