// Package continuoustestresult defines the cxcli continuous-test-result commands.
package continuoustestresult

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// continuoustestresultCmd represents the continuous-test-result root command
var continuoustestresultCmd = cmdutils.NewGroupCmd("continuous-test-result", "Actions on continuous test result commands", "continuous-test", "ctr")

func init() {
	cmdutils.AddResourceCommands(continuoustestresultCmd, cxpkg.ContinuousTestResults)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(continuoustestresultCmd)
}
