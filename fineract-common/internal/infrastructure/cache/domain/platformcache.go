package domain

// PlatformCache is the persistent entity for the platform cache configuration.
type PlatformCache struct {
	// ID and audit fields inherited from AbstractPersistableCustom<Long>
	ID        int64
	CacheType *int
}

func NewPlatformCache() *PlatformCache {
	return &PlatformCache{}
}

func (c *PlatformCache) IsNoCachedEnabled() bool {
	if c.CacheType == nil {
		return CacheTypeFromInt(0).IsNoCache()
	}
	return CacheTypeFromInt(*c.CacheType).IsNoCache()
}

func (c *PlatformCache) IsEhcacheEnabled() bool {
	if c.CacheType == nil {
		return CacheTypeFromInt(0).IsEhcache()
	}
	return CacheTypeFromInt(*c.CacheType).IsEhcache()
}

func (c *PlatformCache) IsDistributedCacheEnabled() bool {
	if c.CacheType == nil {
		return CacheTypeFromInt(0).IsDistributedCache()
	}
	return CacheTypeFromInt(*c.CacheType).IsDistributedCache()
}

func (c *PlatformCache) SetCacheType(t *int) {
	if t != nil {
		c.CacheType = t
	}
}
