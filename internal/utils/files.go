package utils

import (
	"errors"
	"os"
	"path"
	"path/filepath"
)

// CheckIfFileExists returns an error when the file does not exist.
func CheckIfFileExists(file string) error {
	if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}

// WriteFile writes b to the file.
func WriteFile(b []byte, file string) error {
	f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	err = os.WriteFile(file, b, 0o644)
	if err != nil {
		return err
	}

	return nil
}

// GetRelativeFilePathFromParentFile resolves file against the directory of parentFile. An absolute file is
// returned as it is.
func GetRelativeFilePathFromParentFile(parentFile string, file string) string {
	base := filepath.Dir(parentFile)

	if !filepath.IsAbs(file) {
		return path.Join(base, file)
	}
	return file
}
