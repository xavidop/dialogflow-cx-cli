// Package entitytype defines the cxcli entity-type commands.
package entitytype

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
)

// entitytypeCmd represents the entity type root command
var entitytypeCmd = &cobra.Command{
	Use:     "entity-type",
	Aliases: []string{"entity", "type", "et"},
	Short:   "Actions on entity type commands",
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
	rootCmd.AddCommand(entitytypeCmd)
}
