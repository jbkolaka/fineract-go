package data

import (
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CacheData represents a cache type and whether it is enabled.
type CacheData struct {
	CacheType *coredata.EnumOptionData `json:"cacheType"`
	Enabled   bool                     `json:"enabled"`
}
