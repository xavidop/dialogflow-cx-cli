// Package cmdutils has the helpers shared by the commands: flags, input files,
// output and the generic list, get, create, update and delete commands.
package cmdutils

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/xavidop/dialogflow-cx-cli/internal/global"
)

// Names of the flags shared by the export and import commands.
const (
	FlagOutputFile   = "output-file"
	FlagInput        = "input"
	FlagURI          = "uri"
	FlagExportFormat = "export-format"
)

// AddExportFlags adds the flags of an export command: the output file, the
// Cloud Storage URI that replaces it and, when the export has more than one
// format, the export format.
func AddExportFlags(cmd *cobra.Command, defaultFile, formats string) {
	cmd.Flags().StringP(FlagOutputFile, "f", defaultFile, fmt.Sprintf("Output file name. Default: %s (optional)", defaultFile))
	cmd.Flags().String(FlagURI, "", "Cloud Storage URI to export to instead of the output file. Format: gs://<bucket-name>/<object-name> (optional)")
	if formats != "" {
		cmd.Flags().StringP(FlagExportFormat, "t", "blob", fmt.Sprintf("Export format type: %s. Default: blob (optional)", formats))
	}
}

// ExportTarget returns the Cloud Storage URI and the format of an export.
func ExportTarget(cmd *cobra.Command) (uri, format string) {
	uri, _ = cmd.Flags().GetString(FlagURI)
	format, _ = cmd.Flags().GetString(FlagExportFormat)
	return uri, format
}

// WriteExport finishes an export: it writes the content to the output
// file, unless the export went to Cloud Storage.
func WriteExport(cmd *cobra.Command, what string, content []byte) error {
	if uri, _ := cmd.Flags().GetString(FlagURI); uri != "" {
		global.Log.Infof("%s exported to: %s", what, uri)
		return nil
	}

	file, _ := cmd.Flags().GetString(FlagOutputFile)
	if err := os.WriteFile(file, content, 0o644); err != nil {
		return err
	}
	global.Log.Infof("%s exported to file: %s", what, file)
	return nil
}

// AddImportFlags adds the flags of an import command: the input file and
// the Cloud Storage URI that replaces it.
func AddImportFlags(cmd *cobra.Command) {
	cmd.Flags().StringP(FlagInput, "i", "", "Input file name (required unless --uri is set)")
	cmd.Flags().String(FlagURI, "", "Cloud Storage URI to import from instead of the input file. Format: gs://<bucket-name>/<object-name> (optional)")
}

// ImportSource returns the source of an import: the content of the input
// file or the Cloud Storage URI.
func ImportSource(cmd *cobra.Command) (content []byte, uri string, err error) {
	uri, _ = cmd.Flags().GetString(FlagURI)
	file, _ := cmd.Flags().GetString(FlagInput)

	switch {
	case uri != "" && file != "":
		return nil, "", errors.New("--input and --uri cannot be used together")
	case uri != "":
		return nil, uri, nil
	case file != "":
		content, err = os.ReadFile(file)
		return content, "", err
	default:
		return nil, "", errors.New("one of --input and --uri is required")
	}
}
