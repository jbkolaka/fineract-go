package coredomain

// FineractPlatformTenant represents a Fineract tenant.
type FineractPlatformTenant struct {
	ID               *int64
	TenantIdentifier string
	Name             string
	TimezoneID       string
	Connection       *FineractPlatformTenantConnection
}

func NewFineractPlatformTenant(id *int64, tenantIdentifier, name, timezoneID string, connection *FineractPlatformTenantConnection) *FineractPlatformTenant {
	return &FineractPlatformTenant{
		ID:               id,
		TenantIdentifier: tenantIdentifier,
		Name:             name,
		TimezoneID:       timezoneID,
		Connection:       connection,
	}
}

func (t *FineractPlatformTenant) Equal(other *FineractPlatformTenant) bool {
	if t == nil && other == nil {
		return true
	}
	if t == nil || other == nil {
		return false
	}
	return int64PtrEqual(t.ID, other.ID) &&
		t.TenantIdentifier == other.TenantIdentifier &&
		t.Name == other.Name &&
		t.TimezoneID == other.TimezoneID &&
		t.Connection.Equal(other.Connection)
}

func int64PtrEqual(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
