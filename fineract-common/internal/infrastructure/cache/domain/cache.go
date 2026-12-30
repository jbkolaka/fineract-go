package domain

// Cache is the cache abstraction (Spring's Cache) used by services that read or
// evict entries directly.
type Cache interface {
	Get(key any) (any, bool)
	Put(key, value any)
	Evict(key any)
	Clear()
}

// CacheManager is the cache manager abstraction (Spring's CacheManager).
type CacheManager interface {
	GetCache(name string) Cache
	GetCacheNames() []string
}
