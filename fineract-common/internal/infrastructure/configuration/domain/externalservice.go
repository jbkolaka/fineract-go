package domain

// ExternalService is the persistent entity for an external service.
type ExternalService struct {
	// ID and audit fields inherited from AbstractPersistableCustom<Long>
	ID   int64
	Name string
}
