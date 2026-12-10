package utils

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/xavidop/dialogflow-cx-cli/internal/global"
)

// ValidateFileType checks that the file exists and has the fileType extension.
func ValidateFileType(file string, fileType string) error {
	if err := CheckIfFileExists(file); err != nil {
		return err
	}

	if err := ValidFileTypes(file, fileType); err != nil {
		return err
	}

	return nil
}

// ValidFileTypes checks that the extension of the file is fileType.
func ValidFileTypes(file string, fileType string) error {
	fileExtension := filepath.Ext(file)

	if fileExtension != fileType {
		return errors.New("file extension isn't equal to " + fileType)
	}

	return nil
}

// ValidateExportFormat checks that exportFormat is one of the agent export formats.
func ValidateExportFormat(exportFormat string) error {
	if !slices.Contains(global.AgentExportFormats, exportFormat) {
		return fmt.Errorf("invalid export format. These are the valid ones: %v", global.AgentExportFormats)
	}
	return nil
}

// ValidateAgentFileType checks that the extension of the file is valid for an exported agent.
func ValidateAgentFileType(exportOutputFile string) error {
	if !slices.Contains(global.AgentExportOutputFile, filepath.Ext(exportOutputFile)) {
		return fmt.Errorf("invalid file type. These are the valid ones: %v", global.AgentExportOutputFile)
	}
	return nil
}

// ValidateExportOutputFileAndFormatCorrelation checks that the extension of the output file matches the export format.
func ValidateExportOutputFileAndFormatCorrelation(exportOutputFile, exportFormat string) error {
	fileExtension := filepath.Ext(exportOutputFile)
	if err := ValidateAgentFileType(exportOutputFile); err != nil {
		return err
	}
	switch exportFormat {
	case "json":
		if fileExtension != ".zip" {
			return errors.New("the file has to be a .zip file")
		}
	case "blob":
		if fileExtension != ".blob" {
			return errors.New("the file has to be a .blob file")
		}
	}
	return nil
}
