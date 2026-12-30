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

func (c *ConcurrentMapCache) Get(key any) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.entries[key]
	return v, ok
}

func (c *ConcurrentMapCache) Put(key, value any) {
	c.mu.Lock()
	c.entries[key] = value
	c.mu.Unlock()
}

func (c *ConcurrentMapCache) Evict(key any) {
	c.mu.Lock()
	delete(c.entries, key)
	c.mu.Unlock()
}

func (c *ConcurrentMapCache) Clear() {
	c.mu.Lock()
	c.entries = make(map[any]any)
	c.mu.Unlock()
}

type noOpCache struct{}

func (*noOpCache) Get(any) (any, bool) { return nil, false }
func (*noOpCache) Put(any, any)        {}
func (*noOpCache) Evict(any)           {}
func (*noOpCache) Clear()              {}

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
