// Package changelog defines the cxcli changelog commands.
package changelog

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// changelogCmd represents the changelog root command
var changelogCmd = cmdutils.NewGroupCmd("changelog", "Actions on changelog commands", "changelogs", "cl")

func init() {
	cmdutils.AddResourceCommands(changelogCmd, cxpkg.Changelogs)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(changelogCmd)
}
