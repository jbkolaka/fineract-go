package serializer

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/jersey/converter"

// JacksonSerializerAdapter adapts a JSONConverter to the JSON serializer role.
//
// In Java this adapts a JsonConverter<T> to Jackson's JsonSerializer<T>. Go has
// no Jackson JsonSerializer base class — the adapter is a thin wrapper that
// delegates the conversion to the converter. In practice the encoding/json
// MarshalJSON on the wrapper types plays this role.
type JacksonSerializerAdapter[T any] struct {
	converter converter.JSONConverter[T]
}

func NewJacksonSerializerAdapter[T any](conv converter.JSONConverter[T]) *JacksonSerializerAdapter[T] {
	return &JacksonSerializerAdapter[T]{converter: conv}
}

// Serialize converts the value to JSON using the converter.
func (a *JacksonSerializerAdapter[T]) Serialize(value T, generator func(string) error) error {
	return a.converter.ConvertToJSON(value, generator)
}

// IsEmpty delegates the emptiness check to the converter.
func (a *JacksonSerializerAdapter[T]) IsEmpty(value T) bool {
	return a.converter.IsEmpty(value)
}

// HandledType returns the converter's converted type.
func (a *JacksonSerializerAdapter[T]) HandledType() string {
	return a.converter.ConvertedType()
}
