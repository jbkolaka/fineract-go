package data

// CacheSwitchRequest is the request body for switching the cache.
type CacheSwitchRequest struct {
	CacheType *int `json:"cacheType" validate:"required"`
}
