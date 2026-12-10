package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/api/option"
)

func TestCredentialsFileType(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    option.CredentialsType
		wantErr string
	}{
		{name: "service account", content: `{"type": "service_account"}`, want: option.ServiceAccount},
		{name: "gcloud user credentials", content: `{"type": "authorized_user"}`, want: option.AuthorizedUser},
		{name: "workload identity federation", content: `{"type": "external_account"}`, want: option.ExternalAccount},
		{name: "unsupported type", content: `{"type": "something_else"}`, wantErr: `unsupported type "something_else"`},
		{name: "no type", content: `{}`, wantErr: `unsupported type ""`},
		{name: "not json", content: `type: service_account`, wantErr: "is not valid JSON"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "credentials.json")
			if err := os.WriteFile(file, []byte(test.content), 0o600); err != nil {
				t.Fatal(err)
			}

			got, err := CredentialsFileType(file)

			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("got error %v, want one with %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}

	if _, err := CredentialsFileType(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("a missing file was read without an error")
	}
}
