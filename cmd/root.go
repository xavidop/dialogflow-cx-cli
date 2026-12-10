// Package cmd defines the root command of cxcli and wires every command group
// into it.
package cmd

import (
	"os"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	cmdagent "github.com/xavidop/dialogflow-cx-cli/cmd/agent"
	cmdchangelog "github.com/xavidop/dialogflow-cx-cli/cmd/changelog"
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cmdcontinuoustestresult "github.com/xavidop/dialogflow-cx-cli/cmd/continuoustestresult"
	cmdconversation "github.com/xavidop/dialogflow-cx-cli/cmd/conversation"
	cmddeployment "github.com/xavidop/dialogflow-cx-cli/cmd/deployment"
	cmdentitytype "github.com/xavidop/dialogflow-cx-cli/cmd/entitytype"
	environmentCmd "github.com/xavidop/dialogflow-cx-cli/cmd/environment"
	cmdexample "github.com/xavidop/dialogflow-cx-cli/cmd/example"
	cmdexperiment "github.com/xavidop/dialogflow-cx-cli/cmd/experiment"
	cmdflow "github.com/xavidop/dialogflow-cx-cli/cmd/flow"
	cmdflowversion "github.com/xavidop/dialogflow-cx-cli/cmd/flowversion"
	cmdgenerator "github.com/xavidop/dialogflow-cx-cli/cmd/generator"
	cmdintent "github.com/xavidop/dialogflow-cx-cli/cmd/intent"
	cmdlocation "github.com/xavidop/dialogflow-cx-cli/cmd/location"
	cmdoperation "github.com/xavidop/dialogflow-cx-cli/cmd/operation"
	cmdpage "github.com/xavidop/dialogflow-cx-cli/cmd/page"
	cmdplaybook "github.com/xavidop/dialogflow-cx-cli/cmd/playbook"
	cmdplaybookversion "github.com/xavidop/dialogflow-cx-cli/cmd/playbookversion"
	cmdprofileconversation "github.com/xavidop/dialogflow-cx-cli/cmd/profileconversation"
	cmdprofilenlu "github.com/xavidop/dialogflow-cx-cli/cmd/profilenlu"
	cmdsecuritysettings "github.com/xavidop/dialogflow-cx-cli/cmd/securitysettings"
	cmdsession "github.com/xavidop/dialogflow-cx-cli/cmd/session"
	cmdsessionentitytype "github.com/xavidop/dialogflow-cx-cli/cmd/sessionentitytype"
	cmdstt "github.com/xavidop/dialogflow-cx-cli/cmd/stt"
	cmdtestcase "github.com/xavidop/dialogflow-cx-cli/cmd/testcase"
	cmdtestcaseresult "github.com/xavidop/dialogflow-cx-cli/cmd/testcaseresult"
	cmdtool "github.com/xavidop/dialogflow-cx-cli/cmd/tool"
	cmdtoolversion "github.com/xavidop/dialogflow-cx-cli/cmd/toolversion"
	cmdtransitionroutegroup "github.com/xavidop/dialogflow-cx-cli/cmd/transitionroutegroup"
	cmdtts "github.com/xavidop/dialogflow-cx-cli/cmd/tts"
	cmdwebhook "github.com/xavidop/dialogflow-cx-cli/cmd/webhook"

	"github.com/xavidop/dialogflow-cx-cli/internal/global"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "cxcli",
	Short: "Dialogflow CX CLI",
	Long: `Welcome to cxcli!

This utility provides you with an easy way to interact
with your Dialogflow CX agents.

You can find the documentation at https://github.com/xavidop/dialogflow-cx-cli.

Please file all bug reports on GitHub at https://github.com/xavidop/dialogflow-cx-cli/issues.`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			if err := cmd.Help(); err != nil {
				os.Exit(1)
			}
			os.Exit(0)
		}
	},
	PersistentPreRun: func(cmd *cobra.Command, _ []string) {
		cmdutils.PreRun(cmd.Name())
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		global.Log.Error(errors.Errorf("%s", err))
		os.Exit(1)
	}
}

func init() {
	// Add the subcommands
	cmdprofileconversation.Register(rootCmd)
	cmdprofilenlu.Register(rootCmd)
	environmentCmd.Register(rootCmd)
	cmdtts.Register(rootCmd)
	cmdagent.Register(rootCmd)
	cmdintent.Register(rootCmd)
	cmdentitytype.Register(rootCmd)
	cmdstt.Register(rootCmd)
	cmdwebhook.Register(rootCmd)
	cmdflow.Register(rootCmd)
	cmdflowversion.Register(rootCmd)
	cmdgenerator.Register(rootCmd)
	cmdchangelog.Register(rootCmd)
	cmdcontinuoustestresult.Register(rootCmd)
	cmdconversation.Register(rootCmd)
	cmddeployment.Register(rootCmd)
	cmdexample.Register(rootCmd)
	cmdexperiment.Register(rootCmd)
	cmdlocation.Register(rootCmd)
	cmdoperation.Register(rootCmd)
	cmdpage.Register(rootCmd)
	cmdplaybook.Register(rootCmd)
	cmdplaybookversion.Register(rootCmd)
	cmdsecuritysettings.Register(rootCmd)
	cmdsession.Register(rootCmd)
	cmdsessionentitytype.Register(rootCmd)
	cmdtestcase.Register(rootCmd)
	cmdtestcaseresult.Register(rootCmd)
	cmdtool.Register(rootCmd)
	cmdtoolversion.Register(rootCmd)
	cmdtransitionroutegroup.Register(rootCmd)

	// Add the subcommands
	rootCmd.PersistentFlags().BoolVarP(&global.Verbose, "verbose", "v", false, "verbose error output (with stack trace) (optional)")
	rootCmd.PersistentFlags().StringVarP(&global.Credentials, "credentials", "c", "", "Google Cloud credentials JSON file path (optional)")
	rootCmd.PersistentFlags().BoolVarP(&global.SkipUpdate, "skip-update-check", "u", false, "Skip the check for updates check run before every command (optional)")
	rootCmd.PersistentFlags().StringVarP(&global.Output, "output-format", "o", "text", "Output Format. Options: text, json. Default: text (optional)")
}
