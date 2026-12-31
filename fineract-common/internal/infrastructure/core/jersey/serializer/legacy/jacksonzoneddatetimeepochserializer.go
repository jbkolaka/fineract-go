package legacy

import "time"

// JacksonZonedDateTimeEpochSerializer serializes a ZonedDateTime as epoch
// milliseconds.
//
// In Java this is a Jackson JsonSerializer<ZonedDateTime>; Go has no Jackson
// serializer registration — this is the format function a ZonedDateTime wrapper
// type's MarshalJSON would call (or a custom MarshalJSON on the containing
// struct).
type JacksonZonedDateTimeEpochSerializer struct{}

func NewJacksonZonedDateTimeEpochSerializer() *JacksonZonedDateTimeEpochSerializer {
	return &JacksonZonedDateTimeEpochSerializer{}
}

// Serialize returns the epoch milliseconds for the given time, or nil for a nil
// time (serialized as JSON null).
func (s *JacksonZonedDateTimeEpochSerializer) Serialize(value *time.Time) *int64 {
	if value == nil {
		return nil
	}
	millis := value.UnixMilli()
	return &millis
}
