package data

// CacheSwitchResponse is the response body for switching the cache.
type CacheSwitchResponse struct {
	CacheType *int                   `json:"cacheType"`
	Changes   map[string]interface{} `json:"changes"`
}
