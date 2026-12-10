package playbook

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newExportCmd() *cobra.Command {
	flags := cxpkg.Playbooks.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "export [name]",
		Aliases: []string{"exports", "e", "ex"},
		Short:   "export a playbook to a file or to Cloud Storage",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			uri, format := cmdutils.ExportTarget(cmd)

			content, err := cxpkg.ExportPlaybook(context.Background(), cmdutils.Values(cmd, flags), args[0], uri, format)
			if err != nil {
				return err
			}
			return cmdutils.WriteExport(cmd, "Playbook", content)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddExportFlags(cmd, "playbook.blob", "blob or json")
	return cmd
}

func newImportCmd() *cobra.Command {
	flags := cxpkg.Playbooks.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "import",
		Aliases: []string{"imports", "im"},
		Short:   "import a playbook from a file or from Cloud Storage",
		Args:    cobra.NoArgs,
		Run: cmdutils.Run(func(cmd *cobra.Command, _ []string) error {
			content, uri, err := cmdutils.ImportSource(cmd)
			if err != nil {
				return err
			}

			response, err := cxpkg.ImportPlaybook(context.Background(), cmdutils.Values(cmd, flags), content, uri)
			if err != nil {
				return err
			}
			global.Log.Infof("Playbook imported with id: %v", response.GetPlaybook())
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddImportFlags(cmd)
	return cmd
}

func init() {
	playbookCmd.AddCommand(newExportCmd(), newImportCmd())
}
