// Package agent defines the cxcli agent commands.
package agent

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
)

// agentCmd represents the agent root command
var agentCmd = &cobra.Command{
	Use:     "agent",
	Aliases: []string{"agent", "a"},
	Short:   "Actions on agent commands",
	Run: func(cmd *cobra.Command, _ []string) {
		if err := cmd.Help(); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	},
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		cmdutils.PreRun(cmd.Name())
	},
	PersistentPostRun: func(_ *cobra.Command, _ []string) {
	},
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(agentCmd)
}
