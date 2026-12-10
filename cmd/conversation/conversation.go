// Package conversation defines the cxcli conversation commands.
package conversation

import (
	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

// conversationCmd represents the conversation root command
var conversationCmd = cmdutils.NewGroupCmd("conversation", "Actions on conversation commands", "conversations", "conv")

func init() {
	cmdutils.AddResourceCommands(conversationCmd, cxpkg.Conversations)
}

// Register adds the commands of this package to rootCmd.
func Register(rootCmd *cobra.Command) {
	rootCmd.AddCommand(conversationCmd)
}
