package serialization

// FromCommandJSONDeserializer deserializes the JSON of a command into a command
// object.
type FromCommandJSONDeserializer[T any] interface {
	CommandFromCommandJSON(json string) T
	CommandFromCommandJSONWithResourceID(resourceID *int64, json string) T
	CommandFromCommandJSONWithApproval(resourceID *int64, json string, makerCheckerApproval bool) T
}
