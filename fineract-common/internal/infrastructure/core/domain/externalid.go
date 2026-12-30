package domain

// ExternalID is the external identifier type.
type ExternalID struct {
	ValueStr string
}

// IsEmpty reports whether the external ID is empty.
func (e *ExternalID) IsEmpty() bool {
	return e == nil || e.ValueStr == ""
}

// Value returns the external ID string.
func (e *ExternalID) Value() string {
	if e == nil {
		return ""
	}
	return e.ValueStr
}
