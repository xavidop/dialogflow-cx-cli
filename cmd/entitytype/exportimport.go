package entitytype

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newExportCmd() *cobra.Command {
	flags := cxpkg.EntityTypes.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "export [entity-type-name]...",
		Aliases: []string{"exports", "e", "ex"},
		Short:   "export entity types to a file or to Cloud Storage",
		Long: `Export entity types to a file or to Cloud Storage.

Without entity type names, every entity type of the agent is exported.`,
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			uri, format := cmdutils.ExportTarget(cmd)
			locale, _ := cmd.Flags().GetString(cmdutils.FlagLocale)

			content, err := cxpkg.ExportEntityTypes(context.Background(), cmdutils.Values(cmd, flags), args, uri, format, locale)
			if err != nil {
				return err
			}
			return cmdutils.WriteExport(cmd, "Entity types", content)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddExportFlags(cmd, "entity-types.blob", "blob or json")
	cmdutils.AddLocaleFlag(cmd, "entity types")
	return cmd
}

func newImportCmd() *cobra.Command {
	flags := cxpkg.EntityTypes.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "import",
		Aliases: []string{"imports", "im"},
		Short:   "import entity types from a file or from Cloud Storage",
		Args:    cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			content, uri, err := cmdutils.ImportSource(cmd)
			if err != nil {
				return err
			}
			mergeOption, _ := cmd.Flags().GetString("merge-option")
			target, _ := cmd.Flags().GetString("target-entity-type")

			response, err := cxpkg.ImportEntityTypes(context.Background(), cmdutils.Values(cmd, flags), content, uri, mergeOption, target)
			if err != nil {
				return err
			}
			global.Log.Infof("Entity types imported: %d", len(response.GetEntityTypes()))
			return cmdutils.PrintMessage(cmd.OutOrStdout(), response)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddImportFlags(cmd)
	cmd.Flags().String("merge-option", "report-conflict", "What to do when an imported entity type has the display name of an existing one. Possible values: replace, merge, rename, report-conflict or keep. Default: report-conflict (optional)")
	cmd.Flags().String("target-entity-type", "", "Entity type to import the entities into. Only for files with a single entity type (optional)")
	return cmd
}

func init() {
	entitytypeCmd.AddCommand(newExportCmd(), newImportCmd())
}
