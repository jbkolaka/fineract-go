package serializer

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/jersey/converter"

// JacksonDeserializerAdapter adapts a JSONConverter to the JSON deserializer
// role.
//
// In Java this adapts a JsonConverter<T> to Jackson's JsonDeserializer<T>. Go
// has no Jackson JsonDeserializer base class — the adapter delegates the
// parsing to the converter. In practice the encoding/json UnmarshalJSON on the
// wrapper types plays this role.
type JacksonDeserializerAdapter[T any] struct {
	converter converter.JSONConverter[T]
}

func NewJacksonDeserializerAdapter[T any](conv converter.JSONConverter[T]) *JacksonDeserializerAdapter[T] {
	return &JacksonDeserializerAdapter[T]{converter: conv}
}

// Deserialize parses the JSON value using the converter.
func (a *JacksonDeserializerAdapter[T]) Deserialize(parser string) (T, error) {
	return a.converter.ConvertToObject(parser)
}

// HandledType returns the converter's converted type.
func (a *JacksonDeserializerAdapter[T]) HandledType() string {
	return a.converter.ConvertedType()
}
