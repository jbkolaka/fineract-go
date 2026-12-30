// Package serialization mirrors org.apache.fineract.infrastructure.core.serialization.
package serialization

// AbstractFromAPIJSONDeserializer is the Go counterpart of
// org.apache.fineract.infrastructure.core.serialization.AbstractFromApiJsonDeserializer.
type AbstractFromAPIJSONDeserializer[T any] struct{}

func NewAbstractFromAPIJSONDeserializer[T any]() *AbstractFromAPIJSONDeserializer[T] {
	return &AbstractFromAPIJSONDeserializer[T]{}
}
