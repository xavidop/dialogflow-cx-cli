// Package playbook defines the cxcli playbook commands.
package playbook

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// playbookCmd represents the playbook root command
var playbookCmd = cmdutils.NewGroupCmd("playbook", "Actions on playbook commands", "playbooks", "pb")

func init() {
	cmdutils.AddResourceCommands(playbookCmd, cxpkg.Playbooks)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(playbookCmd)
}
