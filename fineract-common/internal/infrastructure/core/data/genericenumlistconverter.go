package data

import "strings"

// GenericEnumListConverter converts a list of enum values to/from a
// comma-separated string column.
//
// In Java this is a JPA AttributeConverter<E extends Enum<E>, String>; Go has
// no JPA attribute converters — this is a generic converter that your ORM's
// custom type mechanism (e.g. GORM's Scanner/Valuer) can wrap.
type GenericEnumListConverter[E comparable] struct {
	values []E
	toName func(E) string
	fromName func(string) E
	isUnique bool
}

func NewGenericEnumListConverter[E comparable](values []E, toName func(E) string, fromName func(string) E, isUnique bool) *GenericEnumListConverter[E] {
	return &GenericEnumListConverter[E]{
		values:   values,
		toName:   toName,
		fromName: fromName,
		isUnique: isUnique,
	}
}

func (c *GenericEnumListConverter[E]) IsUnique() bool {
	return c.isUnique
}

// ConvertToDatabaseColumn converts the enum list to a comma-separated string.
func (c *GenericEnumListConverter[E]) ConvertToDatabaseColumn(values []E) *string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{})
	parts := make([]string, 0, len(values))
	for _, v := range values {
		name := c.toName(v)
		if c.isUnique {
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
		}
		parts = append(parts, name)
	}
	result := strings.Join(parts, ",")
	return &result
}

// ConvertToEntityAttribute converts a comma-separated string to an enum list.
func (c *GenericEnumListConverter[E]) ConvertToEntityAttribute(s *string) []E {
	if s == nil || strings.TrimSpace(*s) == "" {
		return []E{}
	}
	result := make([]E, 0)
	seen := make(map[string]struct{})
	for _, name := range strings.Split(*s, ",") {
		if c.isUnique {
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
		}
		result = append(result, c.fromName(name))
	}
	return result
}
