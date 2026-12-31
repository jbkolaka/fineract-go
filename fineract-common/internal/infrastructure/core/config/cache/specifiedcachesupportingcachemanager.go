package cache

// SpecifiedCacheSupportingCacheManager delegates to a JCacheCacheManager for a
// specified set of cache names and to a no-op cache manager for everything else.
type SpecifiedCacheSupportingCacheManager struct {
	delegateCacheManager *JCacheCacheManager
	noOpCacheManager     *NoOpCacheManager
	supportedCacheNames  map[string]struct{}
}

func NewSpecifiedCacheSupportingCacheManager() *SpecifiedCacheSupportingCacheManager {
	return &SpecifiedCacheSupportingCacheManager{
		supportedCacheNames: make(map[string]struct{}, 16),
	}
}

// AfterPropertiesSet validates the configuration. In Java this is the
// InitializingBean lifecycle hook; call it explicitly during startup.
func (m *SpecifiedCacheSupportingCacheManager) AfterPropertiesSet() error {
	if m.delegateCacheManager == nil {
		panic("cacheManager cannot be null")
	}
	if m.noOpCacheManager == nil {
		panic("delegate cannot be null")
	}
	if len(m.supportedCacheNames) == 0 {
		panic("supportedCacheNames must not be empty")
	}
	m.delegateCacheManager.AfterPropertiesSet()
	return nil
}

// GetCache returns the cache for the given name: the delegate's cache if the
// name is supported, otherwise the no-op cache.
func (m *SpecifiedCacheSupportingCacheManager) GetCache(name string) Cache {
	if _, ok := m.supportedCacheNames[name]; ok {
		if cache := m.delegateCacheManager.GetCache(name); cache != nil {
			return cache
		}
		return m.noOpCacheManager.GetCache(name)
	}
	return m.noOpCacheManager.GetCache(name)
}

// GetCacheNames returns the supported cache names.
func (m *SpecifiedCacheSupportingCacheManager) GetCacheNames() []string {
	names := make([]string, 0, len(m.supportedCacheNames))
	for name := range m.supportedCacheNames {
		names = append(names, name)
	}
	return names
}

func (m *SpecifiedCacheSupportingCacheManager) SetDelegateCacheManager(delegateCacheManager *JCacheCacheManager) {
	m.delegateCacheManager = delegateCacheManager
}

func (m *SpecifiedCacheSupportingCacheManager) SetNoOpCacheManager(noOpCacheManager *NoOpCacheManager) {
	m.noOpCacheManager = noOpCacheManager
}

func (m *SpecifiedCacheSupportingCacheManager) SetSupportedCaches(cacheNames ...string) {
	for _, cacheName := range cacheNames {
		m.supportedCacheNames[cacheName] = struct{}{}
	}
}
