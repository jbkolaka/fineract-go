package serialization

// AbstractFromAPIJSONDeserializer is an abstract implementation of
// FromAPIJSONDeserializer that can be extended for specific commands.
//
// Go has no abstract classes — this is a struct meant to be embedded by concrete
// deserializers, or the interface is implemented directly.
type AbstractFromAPIJSONDeserializer[T any] struct{}

func NewAbstractFromAPIJSONDeserializer[T any]() *AbstractFromAPIJSONDeserializer[T] {
	return &AbstractFromAPIJSONDeserializer[T]{}
}
