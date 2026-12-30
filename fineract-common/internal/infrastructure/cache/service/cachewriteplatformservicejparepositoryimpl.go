package cacheservice

import (
	cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"
	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
)

// CacheWritePlatformServiceJpaRepositoryImpl implements CacheWritePlatformService.
type CacheWritePlatformServiceJpaRepositoryImpl struct {
	configurationDomainService configurationdomain.ConfigurationDomainService
	cacheService               *RuntimeDelegatingCacheManager
}

func NewCacheWritePlatformServiceJpaRepositoryImpl(
	configurationDomainService configurationdomain.ConfigurationDomainService,
	cacheService *RuntimeDelegatingCacheManager,
) *CacheWritePlatformServiceJpaRepositoryImpl {
	return &CacheWritePlatformServiceJpaRepositoryImpl{
		configurationDomainService: configurationDomainService,
		cacheService:               cacheService,
	}
}

var _ CacheWritePlatformService = (*CacheWritePlatformServiceJpaRepositoryImpl)(nil)

// SwitchToCache switches the cache to the given type.
//
// In Java this is annotated with @Transactional; in Go the transaction boundary
// is managed by the caller (e.g. a middleware or the service layer), so it is
// not represented here.
func (s *CacheWritePlatformServiceJpaRepositoryImpl) SwitchToCache(toCacheType cachedomain.CacheType) (map[string]interface{}, error) {
	ehCacheEnabled, err := s.configurationDomainService.IsEhcacheEnabled()
	if err != nil {
		return nil, err
	}

	changes, err := s.cacheService.SwitchToCache(ehCacheEnabled, toCacheType)
	if err != nil {
		return nil, err
	}

	if len(changes) > 0 {
		if err := s.configurationDomainService.UpdateCache(toCacheType); err != nil {
			return nil, err
		}
	}

	return changes, nil
}
