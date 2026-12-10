package toolversion

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newRestoreCmd() *cobra.Command {
	flags := cxpkg.ToolVersions.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "restore [name]",
		Aliases: []string{"restores", "r", "re"},
		Short:   "restore a tool to one of its versions",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			response, err := cxpkg.RestoreToolVersion(context.Background(), cmdutils.Values(cmd, flags), args[0])
			if err != nil {
				return err
			}
			global.Log.Infof("Tool restored: %v", response.GetTool().GetName())
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	return cmd
}

func init() {
	toolversionCmd.AddCommand(newRestoreCmd())
}
