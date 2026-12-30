package cacheservice

import "sync"

// ConcurrentMapCache is an in-memory Cache implementation.
type ConcurrentMapCache struct {
	name    string
	mu      sync.RWMutex
	entries map[any]any
}

func NewConcurrentMapCache(name string) *ConcurrentMapCache {
	return &ConcurrentMapCache{name: name, entries: make(map[any]any)}
}

func (c *ConcurrentMapCache) Clear() {
	c.mu.Lock()
	c.entries = make(map[any]any)
	c.mu.Unlock()
}

type noOpCache struct{}

func (*noOpCache) Clear() {}

type noOpCacheManager struct {
	cache noOpCache
}

func newNoOpCacheManager() CacheManager {
	return &noOpCacheManager{}
}

func (m *noOpCacheManager) GetCache(name string) Cache {
	return &m.cache
}

func (m *noOpCacheManager) GetCacheNames() []string {
	return nil
}
