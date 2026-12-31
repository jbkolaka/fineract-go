package legacy

import (
	"time"
)

// JacksonLocalDateArraySerializer serializes a LocalDate as a [year, month, day]
// array (the legacy Jackson 2 format for LocalDates inside collections).
//
// In Java this is a Jackson JsonSerializer<LocalDate>; Go has no Jackson
// serializer registration — this is the format function a LocalDateArray
// wrapper type's MarshalJSON would call (or a custom MarshalJSON on the
// containing struct for array-format fields).
type JacksonLocalDateArraySerializer struct{}

func NewJacksonLocalDateArraySerializer() *JacksonLocalDateArraySerializer {
	return &JacksonLocalDateArraySerializer{}
}

// Serialize returns the [year, month, day] array for the given date, or nil for
// a nil date (serialized as JSON null).
func (s *JacksonLocalDateArraySerializer) Serialize(value *time.Time) []int {
	if value == nil {
		return nil
	}
	return []int{value.Year(), int(value.Month()), value.Day()}
}
