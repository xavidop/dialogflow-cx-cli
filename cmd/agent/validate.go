package agent

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newValidateCmd() *cobra.Command {
	flags := cxpkg.Agents.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "validate [agent-name]",
		Aliases: []string{"validates", "val"},
		Short:   "validate an agent and show the validation result",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			locale, _ := cmd.Flags().GetString(cmdutils.FlagLocale)

			result, err := cxpkg.ValidateAgent(context.Background(), cmdutils.Values(cmd, flags), args[0], locale)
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
	flags := cxpkg.Agents.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "validation-result [agent-name]",
		Aliases: []string{"validation", "vr"},
		Short:   "show the latest validation result of an agent",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			locale, _ := cmd.Flags().GetString(cmdutils.FlagLocale)

			result, err := cxpkg.GetAgentValidationResult(context.Background(), cmdutils.Values(cmd, flags), args[0], locale)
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
	agentCmd.AddCommand(newValidateCmd(), newValidationResultCmd())
}
