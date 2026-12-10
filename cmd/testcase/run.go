package testcase

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

const environmentUsage = "Environment name to run the test cases in. Default: the draft environment (optional)"

func newRunCmd() *cobra.Command {
	flags := cxpkg.TestCases.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "run [name]",
		Aliases: []string{"runs", "r", "execute"},
		Short:   "run a test case and show its result",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			environment, _ := cmd.Flags().GetString(cxpkg.FlagEnvironment)

			response, err := cxpkg.RunTestCase(context.Background(), cmdutils.Values(cmd, flags), args[0], environment)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), response.GetResult())
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmd.Flags().String(cxpkg.FlagEnvironment, "", environmentUsage)
	return cmd
}

func newBatchRunCmd() *cobra.Command {
	flags := cxpkg.TestCases.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "batch-run [name]...",
		Aliases: []string{"run-all", "br"},
		Short:   "run several test cases and show their results",
		Long: `Run several test cases and show their results.

Without test case names, every test case of the agent is run.`,
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			environment, _ := cmd.Flags().GetString(cxpkg.FlagEnvironment)

			response, err := cxpkg.BatchRunTestCases(context.Background(), cmdutils.Values(cmd, flags), args, environment)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), response)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmd.Flags().String(cxpkg.FlagEnvironment, "", environmentUsage)
	return cmd
}

func newCoverageCmd() *cobra.Command {
	flags := cxpkg.TestCases.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "coverage",
		Aliases: []string{"calculate-coverage", "cov"},
		Short:   "show the test coverage of an agent",
		Args:    cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			coverageType, _ := cmd.Flags().GetString("type")

			coverage, err := cxpkg.CalculateCoverage(context.Background(), cmdutils.Values(cmd, flags), coverageType)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), coverage)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmd.Flags().StringP("type", "t", "", "Coverage type. Possible values: intent, page-transition or transition-route-group (required)")
	cmdutils.MarkRequired(cmd, "type")
	return cmd
}

func init() {
	testcaseCmd.AddCommand(newRunCmd(), newBatchRunCmd(), newCoverageCmd())
}
