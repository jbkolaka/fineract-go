package cache

import (
	cacheservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/service"
)

// PlatformCacheConfiguration wires the cache manager.
//
// In Java this is a Spring @Configuration class implementing CachingConfigurer
// with @EnableCaching. Go has no annotation-based caching configuration, so
// this is a plain provider that returns the RuntimeDelegatingCacheManager as
// the CacheManager implementation. Enable caching in your Go framework's
// configuration (or via your DI wiring) rather than through @EnableCaching.
type PlatformCacheConfiguration struct {
	delegatingCacheManager *cacheservice.RuntimeDelegatingCacheManager
}

func NewPlatformCacheConfiguration(delegatingCacheManager *cacheservice.RuntimeDelegatingCacheManager) *PlatformCacheConfiguration {
	return &PlatformCacheConfiguration{delegatingCacheManager: delegatingCacheManager}
}

// CacheManager returns the delegating cache manager as the CacheManager
// implementation.
func (c *PlatformCacheConfiguration) CacheManager() cacheservice.CacheManager {
	return c.delegatingCacheManager
}
