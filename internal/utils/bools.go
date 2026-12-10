// Package utils has small helpers for files, flag values, validation and
// version checks.
package utils

import "strconv"

// ParseBool parses a boolean flag value such as "true" or "false".
func ParseBool(s string) (bool, error) {
	boolValue, err := strconv.ParseBool(s)
	if err != nil {
		return false, err
	}
	return boolValue, nil
}
