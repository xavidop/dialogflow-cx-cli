// Package generator defines the cxcli generator commands.
package generator

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
)

// generatorCmd represents the generator root command
var generatorCmd = &cobra.Command{
	Use:     "generator",
	Aliases: []string{"g", "gen"},
	Short:   "Actions on generator commands",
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
	rootCmd.AddCommand(generatorCmd)
}
