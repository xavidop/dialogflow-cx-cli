// Package page defines the cxcli page commands.
package page

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// pageCmd represents the page root command
var pageCmd = cmdutils.NewGroupCmd("page", "Actions on page commands", "pages", "pg")

func init() {
	cmdutils.AddResourceCommands(pageCmd, cxpkg.Pages)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(pageCmd)
}
