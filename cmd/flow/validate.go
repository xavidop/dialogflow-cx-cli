package flow

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newValidateCmd() *cobra.Command {
	flags := cxpkg.Flows.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "validate [flow-name]",
		Aliases: []string{"validates", "val"},
		Short:   "validate a flow and show the validation result",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			locale, _ := cmd.Flags().GetString(cmdutils.FlagLocale)

			result, err := cxpkg.ValidateFlow(context.Background(), cmdutils.Values(cmd, flags), args[0], locale)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), result)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddLocaleFlag(cmd, "validation messages")
	return cmd
}

func newValidationResultCmd() *cobra.Command {
	flags := cxpkg.Flows.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "validation-result [flow-name]",
		Aliases: []string{"validation", "vr"},
		Short:   "show the latest validation result of a flow",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			locale, _ := cmd.Flags().GetString(cmdutils.FlagLocale)

			result, err := cxpkg.GetFlowValidationResult(context.Background(), cmdutils.Values(cmd, flags), args[0], locale)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), result)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddLocaleFlag(cmd, "validation messages")
	return cmd
}

func init() {
	flowCmd.AddCommand(newValidateCmd(), newValidationResultCmd())
}
