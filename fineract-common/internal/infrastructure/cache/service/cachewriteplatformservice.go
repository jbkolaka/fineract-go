package cacheservice

import (
	cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"
)

// CacheWritePlatformService writes cache configuration.
type CacheWritePlatformService interface {
	SwitchToCache(cacheType cachedomain.CacheType) (map[string]interface{}, error)
}
