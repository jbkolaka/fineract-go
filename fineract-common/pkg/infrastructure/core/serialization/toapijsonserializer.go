package serialization

// ToAPIJSONSerializer serializes data objects into JSON.
type ToAPIJSONSerializer[T any] interface {
	SerializeObject(object interface{}) string
	SerializeResult(object interface{}) string

	SerializeCollection(settings *APIRequestJSONSerializationSettings, collection []T) string
	SerializeSingle(settings *APIRequestJSONSerializationSettings, single T) string
	SerializePage(settings *APIRequestJSONSerializationSettings, page interface{}) string

	// TODO: TECHDEBT - bottom three will be deprecated going forward to remove
	// need for people to pass full list of supported parameters. It was only
	// used in cases where the partial response features was used (fields=x,y,x)
	// to report error if incorrect field was passed. From now on it will just
	// ignore unknown fields and fail silently
	SerializeCollectionWithParameters(settings *APIRequestJSONSerializationSettings, collection []T, supportedResponseParameters map[string]struct{}) string
	SerializeSingleWithParameters(settings *APIRequestJSONSerializationSettings, single T, supportedResponseParameters map[string]struct{}) string
	SerializePageWithParameters(settings *APIRequestJSONSerializationSettings, page interface{}, supportedResponseParameters map[string]struct{}) string
}
