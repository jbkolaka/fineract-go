package converter

// JSONConverter converts a value of type T to/from JSON.
//
// In Java this is a Jackson-centric interface (JsonParser/JsonGenerator); Go has
// no Jackson — the Go equivalents are the encoding/json Marshaler/Unmarshaler
// interfaces (MarshalJSON/UnmarshalJSON on the types) or a library-specific
// converter hook. The interface here mirrors the Java shape (value conversion +
// type name + emptiness check) for structural parity.
type JSONConverter[T any] interface {
	ConvertToObject(parser string) (T, error)
	ConvertToJSON(value T, generator func(string) error) error
	ConvertedType() string
	// IsEmpty reports whether the value counts as empty for NON_EMPTY inclusion.
	IsEmpty(value T) bool
}

// IsEmptyDefault returns whether the value is the zero value (the default
// "isEmpty" for pointers/interfaces, matching the Java default `value == null`).
func IsEmptyDefault[T any](value T) bool {
	var zero T
	return any(value) == any(zero)
}
