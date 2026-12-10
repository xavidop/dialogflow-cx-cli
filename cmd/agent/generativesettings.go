package agent

import (
	"context"

	cxpb "cloud.google.com/go/dialogflow/cx/apiv3beta1/cxpb"
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

const generativeSettingsKind = "generative settings"

func newGenerativeSettingsGetCmd() *cobra.Command {
	flags := cxpkg.Agents.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "get [agent-name]",
		Aliases: []string{"g", "describe"},
		Short:   "get the generative settings of an agent",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			locale, _ := cmd.Flags().GetString(cmdutils.FlagLocale)

			settings, err := cxpkg.GetGenerativeSettings(context.Background(), cmdutils.Values(cmd, flags), args[0], locale)
			if err != nil {
				return err
			}
			return cmdutils.PrintMessage(cmd.OutOrStdout(), settings)
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddLocaleFlag(cmd, generativeSettingsKind)
	return cmd
}

func newGenerativeSettingsUpdateCmd() *cobra.Command {
	flags := cxpkg.Agents.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "update [agent-name]",
		Aliases: []string{"updates", "u"},
		Short:   "update the generative settings of an agent from a file",
		Long: `Update the generative settings of an agent from a JSON or YAML file.

The file describes the generative settings in the format of the Dialogflow
CX API. Only the fields set in the file are updated, unless --update-mask
names the fields to update.`,
		Args: cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			file, _ := cmd.Flags().GetString(cmdutils.FlagFile)
			mask, _ := cmd.Flags().GetStringSlice(cmdutils.FlagUpdateMask)

			settings := &cxpb.GenerativeSettings{}
			if err := cmdutils.ReadMessage(file, settings); err != nil {
				return err
			}
			if _, err := cxpkg.UpdateGenerativeSettings(context.Background(), cmdutils.Values(cmd, flags), args[0], settings, mask); err != nil {
				return err
			}
			global.Log.Infof("Generative settings updated")
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	cmdutils.AddFileFlag(cmd, generativeSettingsKind)
	cmdutils.AddUpdateMaskFlag(cmd)
	return cmd
}

func init() {
	generativeSettingsCmd := cmdutils.NewGroupCmd("generative-settings", "Actions on the generative settings of an agent", "gs")
	generativeSettingsCmd.AddCommand(newGenerativeSettingsGetCmd(), newGenerativeSettingsUpdateCmd())
	agentCmd.AddCommand(generativeSettingsCmd)
}
