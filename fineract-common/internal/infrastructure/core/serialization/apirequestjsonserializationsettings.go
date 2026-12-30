package serialization

// ApiRequestJSONSerializationSettings is the settings for API request JSON serialization.
type ApiRequestJSONSerializationSettings struct {
	ResponseParameters map[string]struct{}
	Template           bool
	MakerCheckerable   bool
	IncludeJSON        bool
}

// ApiRequestJSONSerializationSettingsFrom builds the settings.
func ApiRequestJSONSerializationSettingsFrom(responseParameters map[string]struct{}, template, makerCheckerable, includeJSON bool) *ApiRequestJSONSerializationSettings {
	return &ApiRequestJSONSerializationSettings{
		ResponseParameters: responseParameters,
		Template:           template,
		MakerCheckerable:   makerCheckerable,
		IncludeJSON:        includeJSON,
	}
}
