// Package playbookversion defines the cxcli playbook-version commands.
package playbookversion

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// playbookversionCmd represents the playbook-version root command
var playbookversionCmd = cmdutils.NewGroupCmd("playbook-version", "Actions on playbook version commands", "pv")

func init() {
	cmdutils.AddResourceCommands(playbookversionCmd, cxpkg.PlaybookVersions)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(playbookversionCmd)
}
