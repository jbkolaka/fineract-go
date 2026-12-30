package cacheservice

import (
	"errors"
	"log"

	cachedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/data"
	cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"
	cacheenumerations "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/enumerations"
)

const cacheTypeParameter = "cacheType"

// CacheManager is the cache manager abstraction (Spring's CacheManager).
type CacheManager interface {
	GetCache(name string) Cache
	GetCacheNames() []string
}

// Cache is the cache abstraction (Spring's Cache).
type Cache interface {
	Clear()
}

// RuntimeDelegatingCacheManager delegates to the real CacheManager to use.
//
// By default it is a NoOpCacheManager but we can change that by checking some
// persisted configuration in the database on startup and allow user to switch
// implementation through UI/API.
type RuntimeDelegatingCacheManager struct {
	ehCacheManager      CacheManager
	defaultCacheManager CacheManager
	currentCacheManager CacheManager
}

func NewRuntimeDelegatingCacheManager(ehCacheManager, defaultCacheManager CacheManager) *RuntimeDelegatingCacheManager {
	return &RuntimeDelegatingCacheManager{
		ehCacheManager:      ehCacheManager,
		defaultCacheManager: defaultCacheManager,
		currentCacheManager: defaultCacheManager,
	}
}

var _ CacheManager = (*RuntimeDelegatingCacheManager)(nil)

func (m *RuntimeDelegatingCacheManager) GetCache(name string) Cache {
	return m.currentCacheManager.GetCache(name)
}

func (m *RuntimeDelegatingCacheManager) GetCacheNames() []string {
	return m.currentCacheManager.GetCacheNames()
}

// AfterBegin: transaction lifecycle hooks are forwarded only to the manager that
// is currently active. Before this, the transaction-bound manager cleared the
// shared cache instances on every transaction regardless of the mode, so
// switching to the single-node cache never cached the global configuration.
func (m *RuntimeDelegatingCacheManager) AfterBegin() {
	if transactionBound, ok := m.currentCacheManager.(*TransactionBoundCacheManager); ok {
		transactionBound.AfterBegin()
	}
}

func (m *RuntimeDelegatingCacheManager) AfterCompletion() {
	if transactionBound, ok := m.currentCacheManager.(*TransactionBoundCacheManager); ok {
		transactionBound.AfterCompletion()
	}
}

// RetrieveAll returns the list of cache types. Identity on purpose: tells which
// of the two delegates is the active one.
func (m *RuntimeDelegatingCacheManager) RetrieveAll() ([]*cachedata.CacheData, error) {
	noCacheEnabled := m.currentCacheManager == m.defaultCacheManager
	ehCacheEnabled := m.currentCacheManager == m.ehCacheManager

	noCacheType := cacheenumerations.CacheTypeEnumOptionData(cachedomain.CacheTypeNoCache)
	singleNodeCacheType := cacheenumerations.CacheTypeEnumOptionData(cachedomain.CacheTypeSingleNode)

	noCache := &cachedata.CacheData{
		CacheType: noCacheType,
		Enabled:   noCacheEnabled,
	}
	singleNodeCache := &cachedata.CacheData{
		CacheType: singleNodeCacheType,
		Enabled:   ehCacheEnabled,
	}

	return []*cachedata.CacheData{noCache, singleNodeCache}, nil
}

func (m *RuntimeDelegatingCacheManager) SwitchToCache(ehcacheEnabled bool, toCacheType cachedomain.CacheType) (map[string]interface{}, error) {
	changes := make(map[string]interface{})

	noCacheEnabled := !ehcacheEnabled

	switch toCacheType {
	case cachedomain.CacheTypeInvalid:
		log.Printf("warn: Invalid cache type used")
	case cachedomain.CacheTypeNoCache:
		if !noCacheEnabled {
			changes[cacheTypeParameter] = toCacheType.Value()
		}
		m.currentCacheManager = m.defaultCacheManager
	case cachedomain.CacheTypeSingleNode:
		if !ehcacheEnabled {
			changes[cacheTypeParameter] = toCacheType.Value()
			m.clearEhCache()
		}
		m.currentCacheManager = m.ehCacheManager

		if len(m.currentCacheManager.GetCacheNames()) == 0 {
			log.Printf("error: No caches configured for activated CacheManager %v", m.currentCacheManager)
		}
	case cachedomain.CacheTypeMultiNode:
		return nil, errors.New("Multi node cache is not supported")
	}

	return changes, nil
}

func (m *RuntimeDelegatingCacheManager) clearEhCache() {
	cacheNames := m.ehCacheManager.GetCacheNames()
	for _, cacheName := range cacheNames {
		if cache := m.ehCacheManager.GetCache(cacheName); cache != nil {
			cache.Clear()
		}
	}
}
