// Package environment defines the cxcli environment commands.
package environment

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
)

// environmentCmd represents the environment root command
var environmentCmd = &cobra.Command{
	Use:     "environment",
	Aliases: []string{"env", "e"},
	Short:   "Actions on environment",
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
	rootCmd.AddCommand(environmentCmd)
}
