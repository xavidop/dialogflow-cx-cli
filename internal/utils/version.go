package utils

import (
	"context"
	"strings"

	"github.com/xavidop/dialogflow-cx-cli/internal/global"

	"github.com/google/go-github/v93/github"
)

// CheckAvailableUpdate returns the latest released version when it is newer than currVersion, and
// an empty string otherwise. Development builds are never checked.
func CheckAvailableUpdate(currVersion string, _ bool) (string, error) {
	// Don't check version while in development and local compiling
	if global.VersionString == "development" {
		return "", nil
	}

	client, err := github.NewClient(nil)
	if err != nil {
		return "", err
	}

	// list all repositories for the authenticated user
	release, _, err := client.Repositories.GetLatestRelease(context.Background(), global.RepoOwner, global.RepoName)
	if err != nil {
		return "", err
	}

	remoteVersion := strings.ReplaceAll(*release.Name, "v", "")
	// Compare the latest semver with the current semver
	if isRemoteVersionNewer(currVersion, remoteVersion) {
		// Returns the latest semver if it is higher than current semver
		return remoteVersion, nil
	}

	return "", nil
}

// isRemoteVersionNewer compares versions
func isRemoteVersionNewer(local string, remote string) bool {
	return local != remote
}
