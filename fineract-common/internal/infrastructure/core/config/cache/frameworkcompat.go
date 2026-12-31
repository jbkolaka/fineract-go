package cache

import (
	"time"
)


// But config.FineractProperties doesn't have Cache field; define local override? We'll shadow by local type.
// Actually define cache-specific FineractProperties wrapper.

// Cache template.
type CacheTemplate struct {
	TTL            *time.Duration
	MaximumEntries *int
}

type CacheConfigTemplate struct {
	TTL            time.Duration
	MaximumEntries int
}

type CacheConfigBlock struct {
	DefaultTemplate CacheConfigTemplate
	CustomTemplates map[string]*CacheTemplate
}

// Override FineractProperties with cache field by new type.
type FineractPropertiesWithCache struct {
	Cache CacheConfigBlock
}

type FineractProperties struct {
	Cache struct {
		DefaultTemplate struct {
			TTL            time.Duration
			MaximumEntries int
		}
		CustomTemplates map[string]*CacheTemplate
	}
}

// Minimal cache framework types.
type CacheManager struct{}
func (m *CacheManager) GetCache(name string) interface{} { return nil }
func (m *CacheManager) CreateCache(name string, cfg interface{}) {}
func (m *CacheManager) GetCacheNames() []string { return nil }

type JCacheCacheManager struct{}
func NewJCacheCacheManager() *JCacheCacheManager { return &JCacheCacheManager{} }
func (m *JCacheCacheManager) SetCacheManager(cm *CacheManager) {}
func (m *JCacheCacheManager) AfterPropertiesSet() {}
func (m *JCacheCacheManager) GetCache(name string) Cache { return nil }

type NoOpCacheManager struct{}
func NewNoOpCacheManager() *NoOpCacheManager { return &NoOpCacheManager{} }
func (m *NoOpCacheManager) GetCache(name string) Cache { return nil }

type TransactionBoundCacheManager struct{}
func NewTransactionBoundCacheManager(m *SpecifiedCacheSupportingCacheManager) *TransactionBoundCacheManager { return &TransactionBoundCacheManager{} }

type Cache interface {
	Get(name string) interface{}
}

type JCacheConfiguration struct{}

func CachingGetCachingProvider() interface{ GetCacheManager() *CacheManager } {
	return &cachingProvider{}
}
type cachingProvider struct{}
func (c *cachingProvider) GetCacheManager() *CacheManager { return &CacheManager{} }

// Configuration helpers (no-ops).
func Eh107ConfigurationFromEhcacheCacheConfiguration(b interface{}) *JCacheConfiguration { return &JCacheConfiguration{} }
// CacheConfigurationBuilderNewCacheConfigurationBuilder signature used as function returning builder.
func CacheConfigurationBuilderNewCacheConfigurationBuilder(a, b interface{}, c interface{}) *cacheConfigBuilder { return &cacheConfigBuilder{} }
type cacheConfigBuilder struct{}
func (b *cacheConfigBuilder) WithExpiry(p interface{}) *cacheConfigBuilder { return b }
func (b *cacheConfigBuilder) Build() interface{} { return nil }

var ObjectType interface{} = struct{}{}

func ResourcePoolsBuilderHeap(n int) interface{} { return nil }

func ExpiryPolicyBuilderTimeToLiveExpiration(d time.Duration) interface{} { return nil }

