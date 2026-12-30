package api

import (
	coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// FormatExternalID serializes an ExternalID to a string, or nil if nil/empty.
// This replaces the Gson JsonSerializer adapter; in Go, use a custom
// MarshalJSON on the type or this helper function.
func FormatExternalID(src *coredomain.ExternalID) *string {
	if src == nil || src.IsEmpty() {
		return nil
	}
	v := src.Value()
	return &v
}
