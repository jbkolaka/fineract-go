package domain

import "sync"

var (
	tenantRoundingModesMu sync.RWMutex
	tenantRoundingModes   = make(map[string]int)
)

// InitializeTenantRoundingMode stores the rounding mode configured for a
// tenant. The Go counterpart keeps the value in an in-process registry.
func InitializeTenantRoundingMode(tenantIdentifier string, roundingMode int) {
	tenantRoundingModesMu.Lock()
	tenantRoundingModes[tenantIdentifier] = roundingMode
	tenantRoundingModesMu.Unlock()
}

// IsTenantInitialized reports whether a rounding mode has been initialized for
// the tenant.
func IsTenantInitialized(tenantIdentifier string) bool {
	tenantRoundingModesMu.RLock()
	_, ok := tenantRoundingModes[tenantIdentifier]
	tenantRoundingModesMu.RUnlock()
	return ok
}

// TenantRoundingMode returns the initialized rounding mode for a tenant.
func TenantRoundingMode(tenantIdentifier string) (int, bool) {
	tenantRoundingModesMu.RLock()
	mode, ok := tenantRoundingModes[tenantIdentifier]
	tenantRoundingModesMu.RUnlock()
	return mode, ok
}
