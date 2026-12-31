package data

import (
	"encoding/json"
	"strconv"
)

const (
	SCBadRequest          = 400
	SCUnauthorized        = 401
	SCForbidden           = 403
	SCNotFound            = 404
	SCMethodNotAllowed    = 405
	SCConflict            = 409
	SCInternalServerError = 500
	SCNotImplemented      = 501
	SCServiceUnavailable  = 503
)

// APIGlobalErrorResponse is the global API error response.
type APIGlobalErrorResponse struct {
	DeveloperMessage             string               `json:"developerMessage"`
	HTTPStatusCode               string               `json:"httpStatusCode"`
	DefaultUserMessage           string               `json:"defaultUserMessage"`
	UserMessageGlobalisationCode string               `json:"userMessageGlobalisationCode"`
	Errors                       []*APIParameterError `json:"errors"`
}

func (r *APIGlobalErrorResponse) ErrorsList() []*APIParameterError {
	return r.Errors
}

func createAPIGlobalErrorResponse(statusCode int, msgCode, developerMessage, defaultUserMessage string, errors []*APIParameterError) *APIGlobalErrorResponse {
	return &APIGlobalErrorResponse{
		HTTPStatusCode:               strconv.Itoa(statusCode),
		UserMessageGlobalisationCode: msgCode,
		DeveloperMessage:             developerMessage,
		DefaultUserMessage:           defaultUserMessage,
		Errors:                       errors,
	}
}

// APIGlobalErrorResponseUnauthenticated creates an unauthenticated error response.
func APIGlobalErrorResponseUnauthenticated() *APIGlobalErrorResponse {
	return createAPIGlobalErrorResponse(SCUnauthorized, "error.msg.not.authenticated",
		"Invalid authentication details were passed in api request.", "Unauthenticated. Please login.", nil)
}

// APIGlobalErrorResponseInvalidTenantIdentifier creates an invalid tenant error response.
func APIGlobalErrorResponseInvalidTenantIdentifier() *APIGlobalErrorResponse {
	return createAPIGlobalErrorResponse(SCUnauthorized, "error.msg.invalid.tenant.identifier",
		"Invalid tenant details were passed in api request.", "Invalid tenant identifier provided with request.", nil)
}

// APIGlobalErrorResponseInvalidInstanceTypeMethod creates an invalid instance type error response.
func APIGlobalErrorResponseInvalidInstanceTypeMethod(method string) *APIGlobalErrorResponse {
	return createAPIGlobalErrorResponse(SCMethodNotAllowed, "error.msg.invalid.instance.type",
		"Invalid instance type called in api request for the method "+method,
		"Invalid method "+method+" used with request to this instance type.", nil)
}

// APIGlobalErrorResponseLoanIsLocked creates a loan-locked error response.
func APIGlobalErrorResponseLoanIsLocked(loanID int64) *APIGlobalErrorResponse {
	msg := "Loan is locked by the COB job. Loan ID: " + strconv.FormatInt(loanID, 10)
	return createAPIGlobalErrorResponse(SCConflict, "error.msg.loan.locked", msg, msg, nil)
}

// APIGlobalErrorResponseConflict creates a conflict error response.
func APIGlobalErrorResponseConflict(typeName, identifier string) *APIGlobalErrorResponse {
	details := ""
	if typeName == "" {
		typeName = "unknown"
	} else {
		details = " on " + typeName
	}
	if identifier != "" {
		details += " [" + identifier + "]"
	}
	msg := "The server is currently unable to handle the request due to concurrent modification " + details + ", please try again"
	return createAPIGlobalErrorResponse(SCConflict, "error.msg.platform.service."+typeName+".conflict", msg, msg, nil)
}

// APIGlobalErrorResponseUnauthorized creates an unauthorized error response.
func APIGlobalErrorResponseUnauthorized(defaultUserMessage string) *APIGlobalErrorResponse {
	msgCode := "error.msg.not.authorized"
	errors := []*APIParameterError{APIParameterErrorGeneralError(msgCode, defaultUserMessage)}
	return createAPIGlobalErrorResponse(SCForbidden, msgCode,
		"The user associated with credentials passed on this request does not have sufficient privileges to perform this action.",
		"Insufficient privileges to perform this action.", errors)
}

// APIGlobalErrorResponseDomainRuleViolation creates a domain rule violation error response.
func APIGlobalErrorResponseDomainRuleViolation(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *APIGlobalErrorResponse {
	errors := []*APIParameterError{APIParameterErrorGeneralError(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...)}
	return createAPIGlobalErrorResponse(SCForbidden, "validation.msg.domain.rule.violation",
		"Request was understood but caused a domain rule violation.", "Errors contain reason for domain rule violation.", errors)
}

// APIGlobalErrorResponseNotImplemented creates a not-implemented error response.
func APIGlobalErrorResponseNotImplemented(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *APIGlobalErrorResponse {
	errors := []*APIParameterError{APIParameterErrorGeneralError(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...)}
	return createAPIGlobalErrorResponse(SCNotImplemented, "validation.msg.not.implemented",
		"Request was understood but not implemented.", "Errors contain reason for not implemented violation.", errors)
}

// APIGlobalErrorResponseDataIntegrityError creates a data integrity error response.
func APIGlobalErrorResponseDataIntegrityError(globalisationMessageCode, defaultUserMessage, parameterName string, defaultUserMessageArgs ...interface{}) *APIGlobalErrorResponse {
	developerMessage := "The request caused a data integrity issue to be fired by the database."
	errors := []*APIParameterError{APIParameterErrorParameterErrorSimple(globalisationMessageCode, defaultUserMessage, parameterName, defaultUserMessageArgs...)}
	return createAPIGlobalErrorResponse(SCForbidden, globalisationMessageCode, developerMessage, defaultUserMessage, errors)
}

// APIGlobalErrorResponseNotFound creates a not-found error response.
func APIGlobalErrorResponseNotFound(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *APIGlobalErrorResponse {
	msg := "The requested resource is not available."
	errors := []*APIParameterError{APIParameterErrorResourceIdentifierNotFound(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...)}
	return createAPIGlobalErrorResponse(SCNotFound, "error.msg.resource.not.found", msg, msg, errors)
}

// APIGlobalErrorResponseBadClientRequest creates a bad-client-request error response.
func APIGlobalErrorResponseBadClientRequest(globalisationMessageCode, defaultUserMessage string, errors []*APIParameterError) *APIGlobalErrorResponse {
	return createAPIGlobalErrorResponse(SCBadRequest, globalisationMessageCode,
		"The request was invalid. This typically will happen due to validation errors which are provided.", defaultUserMessage, errors)
}

// APIGlobalErrorResponseBadClientRequestSimple creates a bad-client-request error response with no errors.
func APIGlobalErrorResponseBadClientRequestSimple(globalisationMessageCode, defaultUserMessage string) *APIGlobalErrorResponse {
	return APIGlobalErrorResponseBadClientRequest(globalisationMessageCode, defaultUserMessage, []*APIParameterError{})
}

// APIGlobalErrorResponseJobIsDisabled creates a job-disabled error response.
func APIGlobalErrorResponseJobIsDisabled(globalisationMessageCode, defaultUserMessage string) *APIGlobalErrorResponse {
	return createAPIGlobalErrorResponse(SCForbidden, globalisationMessageCode, defaultUserMessage, defaultUserMessage, nil)
}

// APIGlobalErrorResponseServerSideError creates a server-side error response.
func APIGlobalErrorResponseServerSideError(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *APIGlobalErrorResponse {
	msg := "An unexpected error occurred on the platform server."
	errors := []*APIParameterError{APIParameterErrorGeneralError(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...)}
	return createAPIGlobalErrorResponse(SCInternalServerError, "error.msg.platform.server.side.error", msg, msg, errors)
}

// APIGlobalErrorResponseServiceUnavailable creates a service-unavailable error response.
func APIGlobalErrorResponseServiceUnavailable(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *APIGlobalErrorResponse {
	msg := "The server is currently unable to handle the request , please try after some time."
	errors := []*APIParameterError{APIParameterErrorGeneralError(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...)}
	return createAPIGlobalErrorResponse(SCServiceUnavailable, "error.msg.platform.service.unavailable", msg, msg, errors)
}

// ToJSON serializes the response to JSON.
func (r *APIGlobalErrorResponse) ToJSON() (string, error) {
	b, err := json.Marshal(r)
	return string(b), err
}
