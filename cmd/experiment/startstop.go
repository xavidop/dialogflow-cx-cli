package experiment

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func newStartCmd() *cobra.Command {
	flags := cxpkg.Experiments.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "start [name]",
		Aliases: []string{"starts"},
		Short:   "start an experiment",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			experiment, err := cxpkg.StartExperiment(context.Background(), cmdutils.Values(cmd, flags), args[0])
			if err != nil {
				return err
			}
			global.Log.Infof("Experiment started. State: %v", experiment.GetState())
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	return cmd
}

func newStopCmd() *cobra.Command {
	flags := cxpkg.Experiments.Parent.Flags()
	cmd := &cobra.Command{
		Use:     "stop [name]",
		Aliases: []string{"stops"},
		Short:   "stop an experiment",
		Args:    cobra.ExactArgs(1),
		Run: cmdutils.Run(func(cmd *cobra.Command, args []string) error {
			experiment, err := cxpkg.StopExperiment(context.Background(), cmdutils.Values(cmd, flags), args[0])
			if err != nil {
				return err
			}
			global.Log.Infof("Experiment stopped. State: %v", experiment.GetState())
			return nil
		}),
	}

	cmdutils.AddFlags(cmd, flags)
	return cmd
}

func init() {
	experimentCmd.AddCommand(newStartCmd(), newStopCmd())
}
