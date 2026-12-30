package command

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	cachedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/data"
)

// CacheSwitchCommand is the command for switching the cache.
type CacheSwitchCommand struct {
	*core.Command[*cachedata.CacheSwitchRequest]
}

func NewCacheSwitchCommand() *CacheSwitchCommand {
	return &CacheSwitchCommand{
		Command: &core.Command[*cachedata.CacheSwitchRequest]{},
	}
}

func (c *CacheSwitchCommand) EntityName() string {
	return "CACHE"
}

func (c *CacheSwitchCommand) ActionName() string {
	return "UPDATE"
}
