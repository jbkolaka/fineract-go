package api

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
)

// ApiRequestParameterHelper processes query parameters for API request features.
type ApiRequestParameterHelper struct{}

func NewApiRequestParameterHelper() *ApiRequestParameterHelper {
	return &ApiRequestParameterHelper{}
}

func (h *ApiRequestParameterHelper) ProcessWithMandatoryParameters(queryParameters QueryParams, mandatoryResponseParameters map[string]struct{}) *serialization.ApiRequestJSONSerializationSettings {
	responseParameters := ExtractFieldsForResponseIfProvided(queryParameters)
	if len(responseParameters) > 0 {
		for k := range mandatoryResponseParameters {
			responseParameters[k] = struct{}{}
		}
	}
	template := Template(queryParameters)
	makerCheckerable := MakerCheckerable(queryParameters)
	includeJSON := IncludeJSON(queryParameters)

	return serialization.ApiRequestJSONSerializationSettingsFrom(responseParameters, template, makerCheckerable, includeJSON)
}

func (h *ApiRequestParameterHelper) Process(queryParameters QueryParams) *serialization.ApiRequestJSONSerializationSettings {
	responseParameters := ExtractFieldsForResponseIfProvided(queryParameters)
	template := Template(queryParameters)
	makerCheckerable := MakerCheckerable(queryParameters)
	includeJSON := IncludeJSON(queryParameters)

	return serialization.ApiRequestJSONSerializationSettingsFrom(responseParameters, template, makerCheckerable, includeJSON)
}
