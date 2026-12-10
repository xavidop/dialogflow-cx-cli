package tool

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newExportCmd() *cobra.Command {
	flags := cxpkg.Tools.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "export [tool-name]...",
		Aliases: []string{"exports", "e", "ex"},
		Short:   "export tools to a file or to Cloud Storage",
		Long: `Export tools to a file or to Cloud Storage.

Without tool names, every tool of the agent is exported.`,
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			uri, _ := cmdutils.ExportTarget(cmd)

			// Blob is the only format tools are exported in.
			content, err := cxpkg.ExportTools(context.Background(), cmdutils.Values(cmd, flags), args, uri, "blob")
			if err != nil {
				return err
			}
			return cmdutils.WriteExport(cmd, "Tools", content)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddExportFlags(cmd, "tools.blob", "")
	return cmd
}

func init() {
	toolCmd.AddCommand(newExportCmd())
}
