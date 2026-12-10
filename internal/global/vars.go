package global

import (
	"github.com/sirupsen/logrus"
	"google.golang.org/api/option"
)

// Log is the logger that every command uses.
var Log logrus.Logger

// Credentials is the path of the credentials file given with the --credentials flag.
var Credentials string

// CredentialsType is the type of the credentials file. It is set together
// with Credentials before a command runs.
var (
	CredentialsType option.CredentialsType
	VersionString   string
	Output          string
	Verbose         bool
	SkipUpdate      bool
)
