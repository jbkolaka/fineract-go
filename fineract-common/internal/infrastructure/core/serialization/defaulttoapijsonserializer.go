package serialization

// DefaultToAPIJSONSerializer is the default implementation of
// ToAPIJSONSerializer.
//
// In Java this uses Gson for serialization with the partial-response
// exclusion/inclusion strategies; Go has no Gson — the Go equivalent is
// encoding/json with the partial-response filtering done by the response
// middleware (the earlier PartialResponseFilter conversion prunes the serialized
// tree).
type DefaultToAPIJSONSerializer[T any] struct {
	excludeNothingWithPrettyPrintingOff *ExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson
	commandProcessingResultSerializer   *CommandProcessingResultJSONSerializer
	helper                              *GoogleGsonSerializerHelper
}

func NewDefaultToAPIJSONSerializer[T any](
	excludeNothingWithPrettyPrintingOff *ExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson,
	commandProcessingResultSerializer *CommandProcessingResultJSONSerializer,
	helper *GoogleGsonSerializerHelper,
) *DefaultToAPIJSONSerializer[T] {
	return &DefaultToAPIJSONSerializer[T]{
		excludeNothingWithPrettyPrintingOff: excludeNothingWithPrettyPrintingOff,
		commandProcessingResultSerializer:   commandProcessingResultSerializer,
		helper:                              helper,
	}
}

func (s *DefaultToAPIJSONSerializer[T]) SerializeResult(object interface{}) string {
	return s.commandProcessingResultSerializer.Serialize(object)
}

func (s *DefaultToAPIJSONSerializer[T]) SerializeObject(object interface{}) string {
	return s.excludeNothingWithPrettyPrintingOff.Serialize(object)
}

func (s *DefaultToAPIJSONSerializer[T]) SerializeCollection(settings *APIRequestJSONSerializationSettings, collection []T) string {
	delegatedSerializer := s.findAppropriateSerializer(settings)
	return s.serializeWithSettings(delegatedSerializer, settings, collection)
}

func (s *DefaultToAPIJSONSerializer[T]) SerializeSingle(settings *APIRequestJSONSerializationSettings, single T) string {
	delegatedSerializer := s.findAppropriateSerializer(settings)
	return s.serializeWithSettingsSingle(delegatedSerializer, settings, single)
}

func (s *DefaultToAPIJSONSerializer[T]) SerializePage(settings *APIRequestJSONSerializationSettings, page interface{}) string {
	delegatedSerializer := s.findAppropriateSerializer(settings)
	return s.serializeWithSettingsSingle(delegatedSerializer, settings, page)
}

func (s *DefaultToAPIJSONSerializer[T]) SerializeCollectionWithParameters(
	settings *APIRequestJSONSerializationSettings, collection []T, supportedResponseParameters map[string]struct{},
) string {
	delegatedSerializer := s.findAppropriateSerializerWithParameters(settings, supportedResponseParameters)
	return s.serializeWithSettings(delegatedSerializer, settings, collection)
}

func (s *DefaultToAPIJSONSerializer[T]) SerializeSingleWithParameters(
	settings *APIRequestJSONSerializationSettings, single T, supportedResponseParameters map[string]struct{},
) string {
	delegatedSerializer := s.findAppropriateSerializerWithParameters(settings, supportedResponseParameters)
	return s.serializeWithSettingsSingle(delegatedSerializer, settings, single)
}

func (s *DefaultToAPIJSONSerializer[T]) SerializePageWithParameters(
	settings *APIRequestJSONSerializationSettings, page interface{}, supportedResponseParameters map[string]struct{},
) string {
	delegatedSerializer := s.findAppropriateSerializerWithParameters(settings, supportedResponseParameters)
	return s.serializeWithSettingsSingle(delegatedSerializer, settings, page)
}

func (s *DefaultToAPIJSONSerializer[T]) serializeWithSettings(gson *Gson, settings *APIRequestJSONSerializationSettings, collection []T) string {
	if gson != nil {
		return s.helper.SerializedJSONFrom(gson, toInterfaceSlice(collection)...)
	}
	return s.SerializeObject(collection)
}

func (s *DefaultToAPIJSONSerializer[T]) serializeWithSettingsSingle(gson *Gson, settings *APIRequestJSONSerializationSettings, dataObject interface{}) string {
	if gson != nil {
		return s.helper.SerializedJSONFrom(gson, dataObject)
	}
	return s.SerializeObject(dataObject)
}

func (s *DefaultToAPIJSONSerializer[T]) findAppropriateSerializerWithParameters(
	settings *APIRequestJSONSerializationSettings, supportedResponseParameters map[string]struct{},
) *Gson {
	if settings.IsPartialResponseRequired() {
		return s.helper.CreateGsonBuilderWithParameterExclusionSerializationStrategy(
			supportedResponseParameters, settings.ParametersForPartialResponse)
	}
	return nil
}

func (s *DefaultToAPIJSONSerializer[T]) findAppropriateSerializer(settings *APIRequestJSONSerializationSettings) *Gson {
	if settings.IsPartialResponseRequired() {
		return s.helper.CreateGsonBuilderForPartialResponseFiltering(settings.ParametersForPartialResponse)
	}
	return nil
}

func toInterfaceSlice[T any](collection []T) []interface{} {
	result := make([]interface{}, len(collection))
	for i, v := range collection {
		result[i] = v
	}
	return result
}
