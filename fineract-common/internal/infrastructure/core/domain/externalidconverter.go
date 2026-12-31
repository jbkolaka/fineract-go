package coredomain

import (
	"strings"
)

// ExternalIdConverter converts an ExternalId to/from a database string column.
//
// In Java this is a JPA AttributeConverter<ExternalId, String> with
// @Converter(autoApply = true). Go has no JPA attribute converters — this is
// the conversion logic you'd wire into your ORM's custom type mechanism (e.g.
// GORM's Scanner/Valuer interfaces).
type ExternalIdConverter struct{}

func (c *ExternalIdConverter) ConvertToDatabaseColumn(externalID *ExternalId) *string {
	if externalID != nil && !externalID.IsEmpty() {
		v := externalID.Value()
		return &v
	}
	return nil
}

func (c *ExternalIdConverter) ConvertToEntityAttribute(externalID *string) *ExternalId {
	if externalID == nil || strings.TrimSpace(*externalID) == "" {
		return EmptyExternalID()
	}
	return NewExternalID(strings.TrimSpace(*externalID))
}
