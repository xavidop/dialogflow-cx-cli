package flowversion

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newLoadCmd() *cobra.Command {
	flags := cxpkg.Versions.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "load [name]",
		Aliases: []string{"loads"},
		Short:   "load a flow version into the draft flow",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			allowOverride, _ := cmd.Flags().GetBool("allow-override-agent-resources")

			if err := cxpkg.LoadVersion(context.Background(), cmdutils.Values(cmd, flags), args[0], allowOverride); err != nil {
				return err
			}
			global.Log.Infof("Flow version loaded")
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmd.Flags().Bool("allow-override-agent-resources", false, "Overrides the agent level resources (intents, entity types and webhooks) with the ones of the version (optional)")
	return cmd
}

func newCompareCmd() *cobra.Command {
	flags := cxpkg.Versions.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "compare [base-version] [target-version]",
		Aliases: []string{"compares", "diff"},
		Short:   "compare two versions of a flow",
		Long: `Compare two versions of a flow.

The version name "draft" stands for the draft of the flow.`,
		Args: cobra.ExactArgs(2),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			locale, _ := cmd.Flags().GetString(cmdutils.FlagLocale)

			comparison, err := cxpkg.CompareVersions(context.Background(), cmdutils.Values(cmd, flags), args[0], args[1], locale)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), comparison)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddLocaleFlag(cmd, "flow")
	return cmd
}

func init() {
	flowversionCmd.AddCommand(newLoadCmd(), newCompareCmd())
}
