package entitytype

import (
	"github.com/xavidop/dialogflow-cx-cli/cmd/cmdutils"
	cxpkg "github.com/xavidop/dialogflow-cx-cli/pkg/cx"
)

func init() {
	// Adds the list and get commands.
	cmdutils.AddResourceCommands(entitytypeCmd, cxpkg.EntityTypes)
}
