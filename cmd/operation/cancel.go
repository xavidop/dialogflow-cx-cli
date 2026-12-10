package operation

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newCancelCmd() *cobra.Command {
	flags := cxpkg.Operations.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "cancel [name]",
		Aliases: []string{"cancels"},
		Short:   "cancel a long-running operation",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			if err := cxpkg.CancelOperation(context.Background(), cmdutils.Values(cmd, flags), args[0]); err != nil {
				return err
			}
			global.Log.Infof("Operation cancelled")
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	return cmd
}

func init() {
	operationCmd.AddCommand(newCancelCmd())
}
