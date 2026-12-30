package api

import (
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
)

// GlobalConfigurationApiResourceSwagger holds the request/response schema
// definitions used for OpenAPI documentation.
type GlobalConfigurationApiResourceSwagger struct{}

// GetGlobalConfigurationsResponse is the response for listing global configurations.
type GetGlobalConfigurationsResponse struct {
	GlobalConfiguration []*configurationdata.GlobalConfigurationPropertyData `json:"globalConfiguration"`
}

// PutGlobalConfigurationsRequest is the request for updating a global configuration.
type PutGlobalConfigurationsRequest struct {
	Enabled     bool    `json:"enabled"`
	Value       *int64  `json:"value"`
	DateValue   *string `json:"dateValue"`
	Locale      *string `json:"locale"`
	DateFormat  *string `json:"dateFormat"`
	StringValue *string `json:"stringValue"`
}

// PutGlobalConfigurationsResponse is the response for updating a global configuration.
type PutGlobalConfigurationsResponse struct {
	ResourceID int64                                          `json:"resourceId"`
	Changes    *PutGlobalConfigurationsResponsechangesSwagger `json:"changes"`
}

// PutGlobalConfigurationsResponsechangesSwagger holds the changes of an update.
type PutGlobalConfigurationsResponsechangesSwagger struct {
	Enabled     bool    `json:"enabled"`
	Value       *int64  `json:"value"`
	DateValue   *string `json:"dateValue"`
	StringValue *string `json:"stringValue"`
}
