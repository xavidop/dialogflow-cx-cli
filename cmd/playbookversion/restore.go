package playbookversion

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newRestoreCmd() *cobra.Command {
	flags := cxpkg.PlaybookVersions.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "restore [name]",
		Aliases: []string{"restores", "r", "re"},
		Short:   "restore a playbook to one of its versions",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			response, err := cxpkg.RestorePlaybookVersion(context.Background(), cmdutils.Values(cmd, flags), args[0])
			if err != nil {
				return err
			}
			global.Log.Infof("Playbook restored: %v", response.GetPlaybook().GetName())
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	return cmd
}

func init() {
	playbookversionCmd.AddCommand(newRestoreCmd())
}
