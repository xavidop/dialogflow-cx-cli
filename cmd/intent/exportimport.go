package intent

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newExportCmd() *cobra.Command {
	flags := cxpkg.Intents.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "export [intent-name]...",
		Aliases: []string{"exports", "e", "ex"},
		Short:   "export intents to a file or to Cloud Storage",
		Long: `Export intents to a file or to Cloud Storage.

Without intent names, every intent of the agent is exported.`,
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			uri, format := cmdutils.ExportTarget(cmd)

			content, err := cxpkg.ExportIntents(context.Background(), cmdutils.Values(cmd, flags), args, uri, format)
			if err != nil {
				return err
			}
			return cmdutils.WriteExport(cmd, "Intents", content)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddExportFlags(cmd, "intents.blob", "blob, json or csv")
	return cmd
}

func newImportCmd() *cobra.Command {
	flags := cxpkg.Intents.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "import",
		Aliases: []string{"imports", "im"},
		Short:   "import intents from a file or from Cloud Storage",
		Args:    cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			content, uri, err := cmdutils.ImportSource(cmd)
			if err != nil {
				return err
			}
			mergeOption, _ := cmd.Flags().GetString("merge-option")

			response, err := cxpkg.ImportIntents(context.Background(), cmdutils.Values(cmd, flags), content, uri, mergeOption)
			if err != nil {
				return err
			}
			global.Log.Infof("Intents imported: %d", len(response.GetIntents()))
			return cmdutils.PrintMessage(cmd.OutOrStdout(), response)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddImportFlags(cmd)
	cmd.Flags().String("merge-option", "report-conflict", "What to do when an imported intent has the display name of an existing one. Possible values: replace, merge, rename, report-conflict or keep. Default: report-conflict (optional)")
	return cmd
}

func init() {
	intentCmd.AddCommand(newExportCmd(), newImportCmd())
}
