// Package sessionentitytype defines the cxcli session-entity-type commands.
package sessionentitytype

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// sessionentitytypeCmd represents the session-entity-type root command
var sessionentitytypeCmd = cmdutils.NewGroupCmd("session-entity-type", "Actions on session entity type commands", "session-entity", "set")

func init() {
	cmdutils.AddResourceCommands(sessionentitytypeCmd, cxpkg.SessionEntityTypes)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(sessionentitytypeCmd)
}
