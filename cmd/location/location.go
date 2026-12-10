// Package location defines the cxcli location commands.
package location

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// locationCmd represents the location root command
var locationCmd = cmdutils.NewGroupCmd("location", "Actions on location commands", "locations", "loc")

func init() {
	cmdutils.AddResourceCommands(locationCmd, cxpkg.Locations)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(locationCmd)
}
