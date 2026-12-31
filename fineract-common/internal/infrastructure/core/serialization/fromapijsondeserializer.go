package serialization

// FromAPIJSONDeserializer deserializes the JSON of an API request into a command.
type FromAPIJSONDeserializer[T any] interface {
	CommandFromAPIJSON(json string) T
}
