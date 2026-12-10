// Package transitionroutegroup defines the cxcli transition-route-group commands.
package transitionroutegroup

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// transitionroutegroupCmd represents the transition-route-group root command
var transitionroutegroupCmd = cmdutils.NewGroupCmd("transition-route-group", "Actions on transition route group commands", "trg", "route-group")

func init() {
	cmdutils.AddResourceCommands(transitionroutegroupCmd, cxpkg.TransitionRouteGroups)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(transitionroutegroupCmd)
}
