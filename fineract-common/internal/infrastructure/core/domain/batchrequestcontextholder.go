package coredomain

import "sync"

// BatchRequestContextHolder holds the batch request context.
//
// In Java this uses ThreadLocal storage; Go has no thread-local — the
// equivalent is to pass this state through a context.Context or use a
// goroutine-local mechanism. My conversion uses package-level state guarded by
// a mutex, which is not per-goroutine — flagged for redesign if concurrent
// batch requests are possible. The idiomatic Go approach is a context.Context
// value carrying these attributes.
type BatchRequestContextHolder struct{}

var (
	batchContextMu              sync.RWMutex
	batchAttributes             map[string]interface{}
	batchTransaction            interface{}
	batchIsEnclosingTransaction bool
)

// IsBatchRequest returns true if the batch attributes are set.
func BatchRequestContextHolderIsBatchRequest() bool {
	batchContextMu.RLock()
	defer batchContextMu.RUnlock()
	return batchAttributes != nil
}

// GetRequestAttributes returns the batch attributes.
func BatchRequestContextHolderGetRequestAttributes() map[string]interface{} {
	batchContextMu.RLock()
	defer batchContextMu.RUnlock()
	return batchAttributes
}

// SetRequestAttributes sets the batch attributes.
func BatchRequestContextHolderSetRequestAttributes(requestAttributes map[string]interface{}) {
	batchContextMu.Lock()
	defer batchContextMu.Unlock()
	batchAttributes = requestAttributes
}

// ResetRequestAttributes resets the batch attributes.
func BatchRequestContextHolderResetRequestAttributes() {
	batchContextMu.Lock()
	defer batchContextMu.Unlock()
	batchAttributes = nil
}

// IsEnclosingTransaction returns true if the batch attributes are set and the
// enclosing transaction flag is true.
func BatchRequestContextHolderIsEnclosingTransaction() bool {
	batchContextMu.RLock()
	defer batchContextMu.RUnlock()
	return batchIsEnclosingTransaction
}

func BatchRequestContextHolderSetIsEnclosingTransaction(isEnclosingTransaction bool) {
	batchContextMu.Lock()
	defer batchContextMu.Unlock()
	batchIsEnclosingTransaction = isEnclosingTransaction
}

func BatchRequestContextHolderResetIsEnclosingTransaction() {
	batchContextMu.Lock()
	defer batchContextMu.Unlock()
	batchIsEnclosingTransaction = false
}

func BatchRequestContextHolderGetTransaction() interface{} {
	batchContextMu.RLock()
	defer batchContextMu.RUnlock()
	return batchTransaction
}

func BatchRequestContextHolderGetEnclosingTransaction() interface{} {
	if BatchRequestContextHolderIsEnclosingTransaction() {
		return BatchRequestContextHolderGetTransaction()
	}
	return nil
}

func BatchRequestContextHolderSetTransaction(transaction interface{}) {
	batchContextMu.Lock()
	defer batchContextMu.Unlock()
	batchTransaction = transaction
}

func BatchRequestContextHolderSetEnclosingTransaction(transaction interface{}) {
	if BatchRequestContextHolderIsEnclosingTransaction() {
		BatchRequestContextHolderSetTransaction(transaction)
	}
}

func BatchRequestContextHolderResetTransaction() {
	batchContextMu.Lock()
	defer batchContextMu.Unlock()
	batchTransaction = nil
}
