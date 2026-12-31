package legacy

// JSONLocalDateArrayFormat marks a type or handler method whose LocalDate
// values must be written as [year, month, day] arrays instead of ISO strings,
// like the legacy Gson serialization.
//
// In Java this is a @Target({TYPE, METHOD}) runtime annotation read by the
// JacksonLocalDateBeanSerializerModifier. Go has no annotation types — the
// equivalent is a marker on the type or on the handler:
//   - on a type: a marker method (IsJSONLocalDateArrayFormat() bool) or a struct
//     tag (json_local_date_array:"true"), checked by your MarshalJSON / JSON
//     library hook;
//   - on a handler method: a registration flag in your router (the Go router's
//     handler metadata) that switches the response encoder to the array format.
//
// The Java Javadoc says: "On a class it applies to the dates of that class; on a
// resource method it applies to every date in the response."
//
// The Go port: annotate the affected DTO structs with the marker, and pass a
// flag to the response encoder for the affected handlers.
type JSONLocalDateArrayFormat interface {
	// marker interface — a type implementing it opts into the array format;
	// alternatively use a struct tag checked by the serializer.
	IsJSONLocalDateArrayFormat() bool
}

// HasJSONLocalDateArrayFormat reports whether the type opts into the array
// format (via the marker interface).
func HasJSONLocalDateArrayFormat[T any]() bool {
	var zero T
	_, ok := any(zero).(JSONLocalDateArrayFormat)
	return ok
}
