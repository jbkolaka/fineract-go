package domain

import (
	"log"

	cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	configurationexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

const (
	ConfigByNameCacheName  = "configByName"
	allPropertiesKeySuffix = "::all"
)

// GlobalConfigurationRepositoryWrapper wraps GlobalConfigurationRepository that
// loads the whole configuration table once per cache lifetime instead of issuing
// one query per property name.
//
// The table is small (a few dozen rows), while a single write request looks up
// the same handful of properties over and over. The cache entry is a map of all
// properties keyed by name, stored under the tenant-scoped key <tenant>::all in
// the configByName cache. With the default transaction-bound cache manager the
// map lives for one transaction, which keeps the consistency guarantees exactly
// as they were (every transaction still starts from the database) with one round
// trip instead of one per property. With the single-node cache the map expires
// with the configured TTL, as the per-name entries did before.
//
// The cached entities never leave this class: they are shared by every thread
// reading the same cache entry, so read callers get a fresh
// GlobalConfigurationPropertyData copy on every call and can never modify the
// cached state.
type GlobalConfigurationRepositoryWrapper struct {
	repository   GlobalConfigurationRepository
	cacheManager cachedomain.CacheManager
}

func NewGlobalConfigurationRepositoryWrapper(
	repository GlobalConfigurationRepository,
	cacheManager cachedomain.CacheManager,
) *GlobalConfigurationRepositoryWrapper {
	return &GlobalConfigurationRepositoryWrapper{
		repository:   repository,
		cacheManager: cacheManager,
	}
}

func (w *GlobalConfigurationRepositoryWrapper) FindOneByNameWithNotFoundDetection(propertyName string) (*configurationdata.GlobalConfigurationPropertyData, error) {
	properties, err := w.allPropertiesByName()
	if err != nil {
		return nil, err
	}
	property, ok := properties[propertyName]
	if !ok || property == nil {
		return nil, configurationexception.NewGlobalConfigurationPropertyNotFoundExceptionByName(propertyName)
	}
	return property.ToData(), nil
}

// FindOneByNameForUpdateWithNotFoundDetection loads a property as a managed
// entity, bypassing the read-only snapshot. Use this when the property is going
// to be modified and saved; read-only callers use
// FindOneByNameWithNotFoundDetection.
func (w *GlobalConfigurationRepositoryWrapper) FindOneByNameForUpdateWithNotFoundDetection(propertyName string) (*GlobalConfigurationProperty, error) {
	property, err := w.repository.FindOneByName(propertyName)
	if err != nil {
		return nil, err
	}
	if property == nil {
		return nil, configurationexception.NewGlobalConfigurationPropertyNotFoundExceptionByName(propertyName)
	}
	return property, nil
}

func (w *GlobalConfigurationRepositoryWrapper) FindOneWithNotFoundDetection(configID int64) (*GlobalConfigurationProperty, error) {
	property, err := w.repository.FindByID(configID)
	if err != nil {
		return nil, err
	}
	if property == nil {
		return nil, configurationexception.NewGlobalConfigurationPropertyNotFoundExceptionByID(configID)
	}
	return property, nil
}

func (w *GlobalConfigurationRepositoryWrapper) Save(globalConfigurationProperty *GlobalConfigurationProperty) error {
	_, err := w.repository.Save(globalConfigurationProperty)
	return err
}

func (w *GlobalConfigurationRepositoryWrapper) SaveAndFlush(globalConfigurationProperty *GlobalConfigurationProperty) error {
	_, err := w.repository.SaveAndFlush(globalConfigurationProperty)
	return err
}

func (w *GlobalConfigurationRepositoryWrapper) Delete(globalConfigurationProperty *GlobalConfigurationProperty) error {
	return w.repository.Delete(globalConfigurationProperty)
}

// RemoveFromCache drops the cached configuration of the current tenant so that
// the next lookup reloads it from the database. The whole map is evicted because
// a change to any property invalidates it.
//
// The eviction happens twice when called inside a transaction: now, and again
// right after the commit. Evicting only before the commit is not enough for a
// cache that outlives the transaction (single-node mode): any lookup between the
// eviction and the commit reloads the not yet committed snapshot and caches it.
// Since the snapshot is a single map for all properties, that would pin the
// stale value of the modified property until the TTL expires.
func (w *GlobalConfigurationRepositoryWrapper) RemoveFromCache() error {
	key := w.allPropertiesKey()
	if err := w.evict(key); err != nil {
		return err
	}
	// The Java version registers an afterCommit synchronization to evict again
	// after commit. Go has no transaction synchronization mechanism; if your
	// transaction framework supports after-commit hooks, register an eviction
	// there.
	return nil
}

func (w *GlobalConfigurationRepositoryWrapper) evict(key string) error {
	cache := w.cacheManager.GetCache(ConfigByNameCacheName)
	if cache != nil {
		cache.Evict(key)
	}
	log.Printf("debug: Global configuration cache evicted")
	return nil
}

func (w *GlobalConfigurationRepositoryWrapper) allPropertiesByName() (map[string]*GlobalConfigurationProperty, error) {
	cache := w.cacheManager.GetCache(ConfigByNameCacheName)
	if cache == nil {
		return w.loadAllPropertiesByName()
	}
	// In Java the cache.get(key, loader) is a computeIfAbsent-style call that
	// loads the map when absent. In Go, implement this with your cache's
	// get-or-load method, or:
	value, ok := cache.Get(w.allPropertiesKey())
	if ok {
		if properties, ok := value.(map[string]*GlobalConfigurationProperty); ok {
			return properties, nil
		}
	}
	properties, err := w.loadAllPropertiesByName()
	if err != nil {
		return nil, err
	}
	cache.Put(w.allPropertiesKey(), properties)
	return properties, nil
}

func (w *GlobalConfigurationRepositoryWrapper) loadAllPropertiesByName() (map[string]*GlobalConfigurationProperty, error) {
	properties, err := w.repository.FindAllReadOnly()
	if err != nil {
		return nil, err
	}
	result := make(map[string]*GlobalConfigurationProperty, len(properties))
	for _, p := range properties {
		if _, exists := result[p.Name]; !exists {
			result[p.Name] = p
		}
	}
	return result, nil
}

func (w *GlobalConfigurationRepositoryWrapper) allPropertiesKey() string {
	return service.GetTenant().TenantIdentifier() + allPropertiesKeySuffix
}
