// Package securitysettings defines the cxcli security-settings commands.
package securitysettings

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// securitysettingsCmd represents the security-settings root command
var securitysettingsCmd = cmdutils.NewGroupCmd("security-settings", "Actions on security settings commands", "security", "ss")

func init() {
	cmdutils.AddResourceCommands(securitysettingsCmd, cxpkg.SecuritySettings)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(securitysettingsCmd)
}
