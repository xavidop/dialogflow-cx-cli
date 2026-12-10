package utils

import (
	"encoding/json"
	"fmt"
	"os"

	"google.golang.org/api/option"
)

// supportedCredentialsTypes are the types of credentials file the
// --credentials flag accepts.
var supportedCredentialsTypes = []option.CredentialsType{
	option.ServiceAccount,
	option.AuthorizedUser,
	option.ImpersonatedServiceAccount,
	option.ExternalAccount,
}

// CredentialsFileType returns the type of a Google Cloud credentials JSON
// file. The Google Cloud libraries only load a credentials file together
// with the type it is expected to have.
func CredentialsFileType(file string) (option.CredentialsType, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("reading the credentials file: %w", err)
	}

	var header struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(content, &header); err != nil {
		return "", fmt.Errorf("the credentials file %s is not valid JSON: %w", file, err)
	}

	for _, supported := range supportedCredentialsTypes {
		if string(supported) == header.Type {
			return supported, nil
		}
	}
	return "", fmt.Errorf("the credentials file %s has the unsupported type %q", file, header.Type)
}
