package cache

import (
	"log"
	"time"
)

// Cache names.
const (
	ConfigByNameCacheName          = "configByName"
	ExternalEventConfigurationCacheName = "externalEventConfiguration"
)

// TRANSACTION_BOUND_CACHE_NAMES are the caches served by the
// transaction-bound manager. They are also registered in the cache explicitly,
// since not all of them are declared through caching annotations (the global
// configuration cache is accessed programmatically) and the single-node mode
// would otherwise have no cache to store them in.
var TransactionBoundCacheNames = []string{ConfigByNameCacheName, ExternalEventConfigurationCacheName}

// CacheConfig configures the cache managers.
//
// In Java this is a @Configuration with @Bean methods for the Ehcache (JCache)
// manager and the transaction-bound manager. Go has no annotation-driven cache
// configuration — this becomes a plain provider that builds the cache managers.
type CacheConfig struct {
	fineractProperties *FineractProperties
}

func NewCacheConfig(fineractProperties *FineractProperties) *CacheConfig {
	return &CacheConfig{fineractProperties: fineractProperties}
}

// DefaultCacheManager returns the transaction-bound cache manager wrapping the
// specified-cache-supporting manager.
func (c *CacheConfig) DefaultCacheManager(ehCacheManager *JCacheCacheManager) *TransactionBoundCacheManager {
	cacheManager := NewSpecifiedCacheSupportingCacheManager()
	cacheManager.SetNoOpCacheManager(NewNoOpCacheManager())
	cacheManager.SetDelegateCacheManager(ehCacheManager)
	cacheManager.SetSupportedCaches(TransactionBoundCacheNames...)
	return NewTransactionBoundCacheManager(cacheManager)
}

// EhCacheManager returns the JCacheCacheManager.
func (c *CacheConfig) EhCacheManager() *JCacheCacheManager {
	jCacheCacheManager := NewJCacheCacheManager()
	jCacheCacheManager.SetCacheManager(c.getInternalEhCacheManager())
	return jCacheCacheManager
}

func (c *CacheConfig) getInternalEhCacheManager() *CacheManager {
	provider := CachingGetCachingProvider()
	cacheManager := provider.GetCacheManager()

	// Default cache configuration template
	defaultTimeToLive := c.fineractProperties.Cache.DefaultTemplate.TTL
	defaultMaxEntries := c.fineractProperties.Cache.DefaultTemplate.MaximumEntries
	defaultTemplate := generateCacheConfiguration(defaultMaxEntries, defaultTimeToLive)

	// In Java, this scans the classpath for @Cacheable/@CacheConfig annotations
	// via Reflections. Go has no runtime annotation scanning — the cache names
	// must be registered explicitly (or supplied via a registration list).
	cacheNames := make(map[string]struct{})
	for _, cacheName := range registeredCacheNames() {
		cacheNames[cacheName] = struct{}{}
	}
	for _, cacheName := range TransactionBoundCacheNames {
		cacheNames[cacheName] = struct{}{}
	}

	// Register the caches into the cache manager
	for cacheName := range cacheNames {
		if cacheManager.GetCache(cacheName) == nil {
			configurationTemplate := c.generateCustomCacheConfiguration(cacheName, defaultTemplate, defaultTimeToLive, defaultMaxEntries)
			cacheManager.CreateCache(cacheName, configurationTemplate)
		}
	}

	incorrectConfigurations := make(map[string]struct{})
	for cacheName := range c.fineractProperties.Cache.CustomTemplates {
		incorrectConfigurations[cacheName] = struct{}{}
	}
	for cacheName := range cacheNames {
		delete(incorrectConfigurations, cacheName)
	}
	if len(incorrectConfigurations) > 0 {
		log.Printf("warn: The following cache configurations are defined but cache does not exists: %v", incorrectConfigurations)
	}
	return cacheManager
}

func (c *CacheConfig) generateCustomCacheConfiguration(
	cacheIdentifier string,
	defaultTemplate *JCacheConfiguration,
	defaultTimeToLive time.Duration,
	defaultMaxEntries int,
) *JCacheConfiguration {
	configurationTemplate := defaultTemplate
	if customTemplate, ok := c.fineractProperties.Cache.CustomTemplates[cacheIdentifier]; ok {
		timeToLiveExpiration := defaultTimeToLive
		if customTemplate.TTL != nil {
			timeToLiveExpiration = *customTemplate.TTL
		}
		maxEntries := defaultMaxEntries
		if customTemplate.MaximumEntries != nil {
			maxEntries = *customTemplate.MaximumEntries
		}
		configurationTemplate = generateCacheConfiguration(maxEntries, timeToLiveExpiration)
	}
	return configurationTemplate
}

func generateCacheConfiguration(defaultMaxEntries int, defaultTimeToLive time.Duration) *JCacheConfiguration {
	return Eh107ConfigurationFromEhcacheCacheConfiguration(
		CacheConfigurationBuilderNewCacheConfigurationBuilder(ObjectType, ObjectType,
			ResourcePoolsBuilderHeap(defaultMaxEntries)).
			WithExpiry(ExpiryPolicyBuilderTimeToLiveExpiration(defaultTimeToLive)).Build())
}

// registeredCacheNames returns the cache names declared via caching
// annotations in the Java code. Go has no runtime annotation scanning, so this
// is a placeholder for your explicit cache-name registration list.
func registeredCacheNames() []string {
	return nil
}
