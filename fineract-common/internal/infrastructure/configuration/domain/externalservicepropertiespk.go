package domain

// ExternalServicePropertiesPK is the composite key for
// ExternalServicesProperties.
type ExternalServicePropertiesPK struct {
	Name              string
	ExternalServiceID *int64
}

func (p ExternalServicePropertiesPK) Equal(other ExternalServicePropertiesPK) bool {
	return p.ExternalServiceID != nil && other.ExternalServiceID != nil &&
		*p.ExternalServiceID == *other.ExternalServiceID && p.Name == other.Name
}
