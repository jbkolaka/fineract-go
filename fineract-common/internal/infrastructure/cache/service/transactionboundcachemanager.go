package cacheservice

// TransactionBoundCacheManager is a cache manager whose entries live for a
// single transaction of the current goroutine.
//
// The supported cache names come from the delegate; every other name resolves
// to a no-op cache. Storage is per-request (see ThreadLocalCacheStore's note on
// Go's lack of thread-local storage — the idiomatic Go approach is to carry
// the store in context.Context): it is cleared when a transaction begins and
// again when it completes, so a transaction always starts from the database,
// but other goroutines' transactions no longer wipe the entries.
//
// It is deliberately not a TransactionLifecycleCallback:
// RuntimeDelegatingCacheManager forwards the transaction hooks only while this
// manager is the active one, so the transaction-scoped clearing never touches
// the caches of another mode.
type TransactionBoundCacheManager struct {
	supportedCacheNames map[string]struct{}
	noOpCacheManager    CacheManager
	store               *CacheStore
}

func NewTransactionBoundCacheManager(delegate CacheManager, store *CacheStore) *TransactionBoundCacheManager {
	supported := make(map[string]struct{})
	for _, name := range delegate.GetCacheNames() {
		supported[name] = struct{}{}
	}
	return &TransactionBoundCacheManager{
		supportedCacheNames: supported,
		noOpCacheManager:    newNoOpCacheManager(),
		store:               store,
	}
}

var _ CacheManager = (*TransactionBoundCacheManager)(nil)

// AfterBegin is called right after a transaction has begun on the current goroutine.
func (m *TransactionBoundCacheManager) AfterBegin() {
	m.store.Clear()
}

// AfterCompletion is called after a transaction has completed (committed or
// rolled back) on the current goroutine.
func (m *TransactionBoundCacheManager) AfterCompletion() {
	m.store.Clear()
}

func (m *TransactionBoundCacheManager) GetCache(name string) Cache {
	if _, ok := m.supportedCacheNames[name]; ok {
		return m.store.GetCache(name)
	}
	return m.noOpCacheManager.GetCache(name)
}

func (m *TransactionBoundCacheManager) GetCacheNames() []string {
	names := make([]string, 0, len(m.supportedCacheNames))
	for name := range m.supportedCacheNames {
		names = append(names, name)
	}
	return names
}
