// Package testcaseresult defines the cxcli test-case-result commands.
package testcaseresult

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// testcaseresultCmd represents the test-case-result root command
var testcaseresultCmd = cmdutils.NewGroupCmd("test-case-result", "Actions on test case result commands", "test-result", "tcr")

func init() {
	cmdutils.AddResourceCommands(testcaseresultCmd, cxpkg.TestCaseResults)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(testcaseresultCmd)
}
