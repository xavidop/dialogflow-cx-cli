package environment

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newHistoryCmd() *cobra.Command {
	flags := cxpkg.Environments.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "history [name]",
		Aliases: []string{"hist", "lookup-history"},
		Short:   "show the history of an environment",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			history, err := cxpkg.LookupEnvironmentHistory(context.Background(), cmdutils.Values(cmd, flags), args[0])
			if err != nil {
				return err
			}
			for _, environment := range history {
				if err := cmdutils.PrintMessage(cmd.OutOrStdout(), environment); err != nil {
					return err
				}
			}
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	return cmd
}

func newDeployFlowCmd() *cobra.Command {
	// The flow version to deploy is addressed as in the flow-version commands.
	flags := cxpkg.Versions.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "deploy-flow [name]",
		Aliases: []string{"deploy"},
		Short:   "deploy a flow version to an environment",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			version, _ := cmd.Flags().GetString("flow-version")

			response, err := cxpkg.DeployFlow(context.Background(), cmdutils.Values(cmd, flags), args[0], version)
			if err != nil {
				return err
			}
			global.Log.Infof("Flow version deployed with deployment id: %v", response.GetDeployment())
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmd.Flags().String("flow-version", "", "Flow version name to deploy (required)")
	cmdutils.MarkRequired(cmd, "flow-version")
	return cmd
}

func init() {
	environmentCmd.AddCommand(newHistoryCmd(), newDeployFlowCmd())
}
