// Package testcase defines the cxcli test-case commands.
package testcase

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// testcaseCmd represents the test-case root command
var testcaseCmd = cmdutils.NewGroupCmd("test-case", "Actions on test case commands", "test-cases", "testcase")

func init() {
	cmdutils.AddResourceCommands(testcaseCmd, cxpkg.TestCases)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(testcaseCmd)
}
