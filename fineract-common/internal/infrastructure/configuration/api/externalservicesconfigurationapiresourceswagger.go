package api

// ExternalServicesConfigurationApiResourceSwagger holds the request schema
// definitions used for OpenAPI documentation.
type ExternalServicesConfigurationApiResourceSwagger struct{}

// PutExternalServiceRequest is the request for updating an external service.
type PutExternalServiceRequest struct {
	// Username example: test@mifos.org
	Username string `json:"username"`
	// Password: SMTP password. Send XXXX, or the masked value returned by GET,
	// to keep the stored password. Example: XXXX
	Password string `json:"password"`
}
