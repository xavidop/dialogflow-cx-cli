// Package toolversion defines the cxcli tool-version commands.
package toolversion

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// toolversionCmd represents the tool-version root command
var toolversionCmd = cmdutils.NewGroupCmd("tool-version", "Actions on tool version commands", "tv")

func init() {
	cmdutils.AddResourceCommands(toolversionCmd, cxpkg.ToolVersions)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(toolversionCmd)
}
