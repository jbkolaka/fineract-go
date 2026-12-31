package legacy

// JSONZonedDateTimeEpochFormat marks a type whose ZonedDateTime properties must
// be serialized as epoch milliseconds, the format the Gson-based serialization
// produced. Resources already serialized by Jackson keep the ISO format.
//
// In Java this is a @Target(TYPE) runtime annotation read by the
// JacksonZonedDateTimeEpochSerializer. Go has no annotation types — the
// equivalent is a marker on the type: a marker method
// (IsJSONZonedDateTimeEpochFormat() bool) or a struct tag
// (json_zoned_date_time_epoch:"true"), checked by your MarshalJSON or JSON
// library hook.
type JSONZonedDateTimeEpochFormat interface {
	// marker interface — a type implementing it opts into the epoch-millis
	// format for its ZonedDateTime properties.
	IsJSONZonedDateTimeEpochFormat() bool
}

// HasJSONZonedDateTimeEpochFormat reports whether the type opts into the
// epoch-millis format (via the marker interface).
func HasJSONZonedDateTimeEpochFormat[T any]() bool {
	var zero T
	_, ok := any(zero).(JSONZonedDateTimeEpochFormat)
	return ok
}
