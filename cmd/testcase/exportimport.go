package testcase

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newExportCmd() *cobra.Command {
	flags := cxpkg.TestCases.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "export",
		Aliases: []string{"exports", "e", "ex"},
		Short:   "export the test cases of an agent to a file or to Cloud Storage",
		Args:    cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			uri, format := cmdutils.ExportTarget(cmd)
			filter, _ := cmd.Flags().GetString("filter")

			content, err := cxpkg.ExportTestCases(context.Background(), cmdutils.Values(cmd, flags), uri, format, filter)
			if err != nil {
				return err
			}
			return cmdutils.WriteExport(cmd, "Test cases", content)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddExportFlags(cmd, "test-cases.blob", "blob or json")
	cmd.Flags().String("filter", "", `Filter of the test cases to export. Example: name = "<test case resource name>" OR tag = "#smoke" (optional)`)
	return cmd
}

func newImportCmd() *cobra.Command {
	flags := cxpkg.TestCases.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "import",
		Aliases: []string{"imports", "im"},
		Short:   "import test cases from a file or from Cloud Storage",
		Args:    cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			content, uri, err := cmdutils.ImportSource(cmd)
			if err != nil {
				return err
			}

			response, err := cxpkg.ImportTestCases(context.Background(), cmdutils.Values(cmd, flags), content, uri)
			if err != nil {
				return err
			}
			global.Log.Infof("Test cases imported: %d", len(response.GetNames()))
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddImportFlags(cmd)
	return cmd
}

func init() {
	testcaseCmd.AddCommand(newExportCmd(), newImportCmd())
}
