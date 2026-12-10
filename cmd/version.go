package cmd

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
)

// VersionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Get cxcli version",
	Run: func(_ *cobra.Command, _ []string) {
		// Not check in development
		cmdutils.CheckUpdate(true)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
