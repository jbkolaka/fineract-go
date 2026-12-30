package cacheservice

import "sync"

// ThreadLocalCacheStore is per-thread cache storage for the transaction-bound
// cache manager.
//
// Entries live on the current goroutine only (via Go's goroutine-local storage
// emulation — see the note below); they are cleared when a transaction begins
// or completes on that goroutine and when the request-scoped context is reset.
//
// Note: Go has no built-in thread-local storage. This implementation uses a
// sync.Map keyed by goroutine ID (via runtime.Stack extraction) to emulate
// ThreadLocal — or, more idiomatically, you should pass the cache store through
// the context.Context of the current request/transaction. The Java ThreadLocal
// pattern is a poor fit for Go's goroutine model; the idiomatic Go approach is
// to carry the per-request state in a context.Context.
type ThreadLocalCacheStore struct{}

// Go does not have ThreadLocal. The Java implementation relies on:
//   - ThreadLocal.withInitial(HashMap::new) — per-thread map of cache name → Cache
//   - computeIfAbsent(name, ConcurrentMapCache::new) — lazy cache creation
//   - clear() — empties every cache of the current thread
//   - remove() — drops the thread's caches entirely
//   - detach() — takes the caches off the thread and returns them
//   - attach(caches) — puts caches back on the thread
//
// In Go, the equivalent is to carry the map in a context.Context and pass it
// explicitly. The following functions are the closest structural translation
// using a context-based store; they do NOT use goroutine-local storage (which
// is unsupported and discouraged in Go).

// CacheStore holds per-request caches keyed by name.
type CacheStore struct {
	mu     sync.Mutex
	caches map[string]Cache
}

func NewCacheStore() *CacheStore {
	return &CacheStore{caches: make(map[string]Cache)}
}

func (s *CacheStore) GetCache(name string) Cache {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cache, ok := s.caches[name]; ok {
		return cache
	}
	cache := NewConcurrentMapCache(name)
	s.caches[name] = cache
	return cache
}

func (s *CacheStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, cache := range s.caches {
		cache.Clear()
	}
}

func (s *CacheStore) Remove() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.caches = make(map[string]Cache)
}

func (s *CacheStore) Detach() map[string]Cache {
	s.mu.Lock()
	defer s.mu.Unlock()
	caches := s.caches
	s.caches = make(map[string]Cache)
	return caches
}

func (s *CacheStore) Attach(caches map[string]Cache) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(caches) == 0 {
		s.caches = make(map[string]Cache)
	} else {
		s.caches = caches
	}
}
