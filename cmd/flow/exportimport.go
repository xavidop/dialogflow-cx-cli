package flow

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newExportCmd() *cobra.Command {
	flags := cxpkg.Flows.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "export [flow-name]",
		Aliases: []string{"exports", "e", "ex"},
		Short:   "export a flow to a file or to Cloud Storage",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			uri, _ := cmdutils.ExportTarget(cmd)
			includeReferencedFlows, _ := cmd.Flags().GetBool("include-referenced-flows")

			content, err := cxpkg.ExportFlow(context.Background(), cmdutils.Values(cmd, flags), args[0], uri, includeReferencedFlows)
			if err != nil {
				return err
			}
			return cmdutils.WriteExport(cmd, "Flow", content)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddExportFlags(cmd, "flow.blob", "")
	cmd.Flags().Bool("include-referenced-flows", false, "Export the flows referenced by this flow too (optional)")
	return cmd
}

func newImportCmd() *cobra.Command {
	flags := cxpkg.Flows.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "import",
		Aliases: []string{"imports", "im"},
		Short:   "import a flow from a file or from Cloud Storage",
		Args:    cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			content, uri, err := cmdutils.ImportSource(cmd)
			if err != nil {
				return err
			}
			importOption, _ := cmd.Flags().GetString("import-option")

			response, err := cxpkg.ImportFlow(context.Background(), cmdutils.Values(cmd, flags), content, uri, importOption)
			if err != nil {
				return err
			}
			global.Log.Infof("Flow imported with id: %v", response.GetFlow())
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddImportFlags(cmd)
	cmd.Flags().String("import-option", "", "What to do with the settings of the flow that the agent does not support, for example a custom NLU. Possible values: keep (the import fails) or fallback (the default settings are used). Default: keep (optional)")
	return cmd
}

func init() {
	flowCmd.AddCommand(newExportCmd(), newImportCmd())
}
