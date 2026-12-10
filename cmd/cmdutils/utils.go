package cmdutils

import (
	"os"

	nested "github.com/antonfisher/nested-logrus-formatter"
	log "github.com/sirupsen/logrus"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
	"github.com/xavidop/dialogflow-cx-cli/internal/utils"
)

// CheckUpdate logs a warning when a newer version of cxcli has been released. When output is
// true it also logs the current version and whether it is the latest one.
func CheckUpdate(output bool) {
	if output {
		global.Log.Infof("Current version: %s", global.VersionString)
	}

	latestVersion, _ := utils.CheckAvailableUpdate(global.VersionString, output)

	if latestVersion != "" {
		global.Log.Warnf("A new version is available: %s. Please update the tool using your package manager or downloading the latest release from GitHub: https://github.com/xavidop/dialogflow-cx-cli/releases/latest", latestVersion)
	} else {
		if output && latestVersion == "" {
			global.Log.Infof("You have installed the latest version!")
		}
	}
}

// PreRun prepares the global state before a command runs: the version, the logger and
// the credentials.
func PreRun(command string) {
	if global.VersionString == "" {
		global.VersionString = "development"
	}

	global.Log = *log.New()

	if global.Output == "json" {
		global.Log.Formatter = new(log.JSONFormatter)
	} else {

		global.Log.Formatter = new(log.TextFormatter)
		global.Log.SetFormatter(&nested.Formatter{
			HideKeys:      false,
			NoFieldsSpace: true,
			ShowFullLevel: true,
			FieldsOrder:   []string{"test-file", "interaction", "check", "input", "validation"},
		})
	}

	if global.Verbose {
		//global.Log.SetReportCaller(true)
		global.Log.SetLevel(log.TraceLevel)
	} else {
		global.Log.SetLevel(log.InfoLevel)
	}

	if global.Credentials != "" {
		credentialsType, err := utils.CredentialsFileType(global.Credentials)
		if err != nil {
			global.Log.Errorf("%s", err.Error())
			os.Exit(1)
		}
		global.CredentialsType = credentialsType
	}

	if !global.SkipUpdate && command != "version" {
		CheckUpdate(false)
	}
}
