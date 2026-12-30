// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/configuration/domain/ConfigurationDomainService.java
package domain

import cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"

// ConfigurationDomainService exposes cache configuration used by the cache
// management service.
type ConfigurationDomainService interface {
	IsEhcacheEnabled() (bool, error)
	UpdateCache(cacheType cachedomain.CacheType) error
}
