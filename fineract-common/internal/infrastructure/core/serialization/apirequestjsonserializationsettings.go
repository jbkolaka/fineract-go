package serialization

// APIRequestJSONSerializationSettings encapsulates the settings that affect how
// JSON is serialized for the response to an API call.
type APIRequestJSONSerializationSettings struct {
	ParametersForPartialResponse map[string]struct{}
	Template                     bool
	MakerCheckerable             bool
	IncludeJSON                  bool
}

// APIRequestJSONSerializationSettingsFrom creates the settings.
func APIRequestJSONSerializationSettingsFrom(
	parametersForPartialResponse map[string]struct{},
	template, makerCheckerable, includeJSON bool,
) *APIRequestJSONSerializationSettings {
	// FIXME - KW - rather than always creating new objects for this could just
	// send by common ones like, prettyprint=false, empty response parameters
	return &APIRequestJSONSerializationSettings{
		ParametersForPartialResponse: parametersForPartialResponse,
		Template:                     template,
		MakerCheckerable:             makerCheckerable,
		IncludeJSON:                  includeJSON,
	}
}

// IsPartialResponseRequired reports whether a partial response is required.
func (s *APIRequestJSONSerializationSettings) IsPartialResponseRequired() bool {
	return len(s.ParametersForPartialResponse) > 0
}

func (s *APIRequestJSONSerializationSettings) IsTemplate() bool {
	return s.Template
}
