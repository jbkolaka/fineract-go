package core

import (
	"errors"
	"fmt"
)

// HTTPError is implemented by all translated Fineract platform exceptions.
type HTTPError interface {
	error
	Status() int
	GlobalErrorResponse() ApiGlobalErrorResponse
}

// InvalidJsonException mirrors org.apache.fineract.infrastructure.core.exception.InvalidJsonException.
type InvalidJsonException struct{}

func (e *InvalidJsonException) Error() string { return "invalid request body" }
func (e *InvalidJsonException) Status() int   { return 400 }
func (e *InvalidJsonException) GlobalErrorResponse() ApiGlobalErrorResponse {
	return NewGlobalErrorResponse(400, "error.msg.invalid.request.body",
		"The JSON provided in the body of the request is invalid or missing.",
		"The JSON provided in the body of the request is invalid or missing.",
		[]ApiParameterError{GeneralError("error.msg.invalid.request.body", "The JSON provided in the body of the request is invalid or missing.")})
}

// UnsupportedParameterException mirrors org.apache.fineract.infrastructure.core.exception.UnsupportedParameterException.
type UnsupportedParameterException struct {
	UnsupportedParameters []string
}

func (e *UnsupportedParameterException) Error() string {
	return fmt.Sprintf("unsupported parameters: %v", e.UnsupportedParameters)
}
func (e *UnsupportedParameterException) Status() int { return 400 }
func (e *UnsupportedParameterException) GlobalErrorResponse() ApiGlobalErrorResponse {
	errs := make([]ApiParameterError, 0, len(e.UnsupportedParameters))
	for _, p := range e.UnsupportedParameters {
		errs = append(errs, ParameterError("error.msg.parameter.unsupported",
			fmt.Sprintf("The parameter %s is not supported.", p), p))
	}
	return NewGlobalErrorResponse(400, "error.msg.unsupported.parameter", "Unsupported parameter.",
		"The request contains unsupported parameters.", errs)
}

// PlatformApiDataValidationException mirrors org.apache.fineract.infrastructure.core.exception.PlatformApiDataValidationException.
type PlatformApiDataValidationException struct {
	Errors []ApiParameterError
}

func (e *PlatformApiDataValidationException) Error() string {
	return "validation errors exist"
}
func (e *PlatformApiDataValidationException) Status() int { return 400 }
func (e *PlatformApiDataValidationException) GlobalErrorResponse() ApiGlobalErrorResponse {
	return NewGlobalErrorResponse(400, "validation.msg.validation.errors.exist", "Validation errors exist.",
		"Validation errors exist.", e.Errors)
}

// UnrecognizedQueryParamException mirrors org.apache.fineract.infrastructure.core.exception.UnrecognizedQueryParamException.
type UnrecognizedQueryParamException struct {
	Key             string
	Value           string
	SupportedValues []any
}

func (e *UnrecognizedQueryParamException) Error() string {
	return fmt.Sprintf("unsupported value for query parameter %s: %s", e.Key, e.Value)
}
func (e *UnrecognizedQueryParamException) Status() int { return 400 }
func (e *UnrecognizedQueryParamException) GlobalErrorResponse() ApiGlobalErrorResponse {
	code := "error.msg.query.parameter.value.unsupported"
	msg := fmt.Sprintf("The query parameter %s has an unsupported value of: %s", e.Key, e.Value)
	return NewGlobalErrorResponse(400, code, msg, msg, []ApiParameterError{
		ParameterError(code, msg, e.Key, e.SupportedValues...),
	})
}

// PlatformDataIntegrityException mirrors org.apache.fineract.infrastructure.core.exception.PlatformDataIntegrityException.
type PlatformDataIntegrityException struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	ParameterName            string
	Args                     []any
}

func (e *PlatformDataIntegrityException) Error() string { return e.DefaultUserMessage }
func (e *PlatformDataIntegrityException) Status() int   { return 403 }
func (e *PlatformDataIntegrityException) GlobalErrorResponse() ApiGlobalErrorResponse {
	return NewGlobalErrorResponse(403, e.GlobalisationMessageCode, e.DefaultUserMessage, e.DefaultUserMessage,
		[]ApiParameterError{ParameterError(e.GlobalisationMessageCode, e.DefaultUserMessage, e.ParameterName, e.Args...)})
}

// PlatformDomainRuleException mirrors org.apache.fineract.infrastructure.core.exception.AbstractPlatformDomainRuleException.
type PlatformDomainRuleException struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	Args                     []any
}

func (e *PlatformDomainRuleException) Error() string { return e.DefaultUserMessage }
func (e *PlatformDomainRuleException) Status() int   { return 403 }
func (e *PlatformDomainRuleException) GlobalErrorResponse() ApiGlobalErrorResponse {
	return NewGlobalErrorResponse(403, "validation.msg.domain.rule.violation",
		"Request was understood but caused a domain rule violation.",
		"Errors contain reason for domain rule violation.",
		[]ApiParameterError{GeneralError(e.GlobalisationMessageCode, e.DefaultUserMessage, e.Args...)})
}

// AbstractPlatformResourceNotFoundException mirrors AbstractPlatformResourceNotFoundException.
type ResourceNotFoundException struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	Args                     []any
}

func (e *ResourceNotFoundException) Error() string { return e.DefaultUserMessage }
func (e *ResourceNotFoundException) Status() int   { return 404 }
func (e *ResourceNotFoundException) GlobalErrorResponse() ApiGlobalErrorResponse {
	return NewGlobalErrorResponse(404, e.GlobalisationMessageCode, e.DefaultUserMessage, e.DefaultUserMessage,
		[]ApiParameterError{GeneralError(e.GlobalisationMessageCode, e.DefaultUserMessage, e.Args...)})
}

// UnAuthenticatedUserException mirrors org.apache.fineract.useradministration.exception.UnAuthenticatedUserException.
type UnAuthenticatedUserException struct{}

func (e *UnAuthenticatedUserException) Error() string { return "unauthenticated" }
func (e *UnAuthenticatedUserException) Status() int   { return 401 }
func (e *UnAuthenticatedUserException) GlobalErrorResponse() ApiGlobalErrorResponse {
	return NewGlobalErrorResponse(401, "error.msg.not.authenticated",
		"Invalid authentication details were passed in api request.", "Unauthenticated. Please login.", nil)
}

// NoAuthorizationException mirrors org.apache.fineract.infrastructure.security.exception.NoAuthorizationException.
type NoAuthorizationException struct {
	Message string
}

func (e *NoAuthorizationException) Error() string {
	if e.Message == "" {
		return "Insufficient privileges to perform this action."
	}
	return e.Message
}
func (e *NoAuthorizationException) Status() int { return 403 }
func (e *NoAuthorizationException) GlobalErrorResponse() ApiGlobalErrorResponse {
	return NewGlobalErrorResponse(403, "error.msg.not.authorized",
		"The user associated with credentials passed on this request does not have sufficient privileges to perform this action.",
		"Insufficient privileges to perform this action.",
		[]ApiParameterError{GeneralError("error.msg.not.authorized", e.Error())})
}

// InputValidationException mirrors org.apache.fineract.infrastructure.security.exception.InputValidationException.
type InputValidationException struct {
	Message string
}

func (e *InputValidationException) Error() string { return e.Message }
func (e *InputValidationException) Status() int   { return 400 }
func (e *InputValidationException) GlobalErrorResponse() ApiGlobalErrorResponse {
	return NewGlobalErrorResponse(400, "validation.msg.invalid.input", e.Message, e.Message,
		[]ApiParameterError{GeneralError("validation.msg.invalid.input", e.Message)})
}

// ConflictException mirrors 409 conflict platform exceptions.
type ConflictException struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	Args                     []any
}

func (e *ConflictException) Error() string { return e.DefaultUserMessage }
func (e *ConflictException) Status() int   { return 409 }
func (e *ConflictException) GlobalErrorResponse() ApiGlobalErrorResponse {
	code := e.GlobalisationMessageCode
	if code == "" {
		code = "error.msg.platform.service.conflict"
	}
	return NewGlobalErrorResponse(409, code, e.DefaultUserMessage, e.DefaultUserMessage,
		[]ApiParameterError{GeneralError(code, e.DefaultUserMessage, e.Args...)})
}

// NotImplementedException mirrors 501 not-implemented platform exceptions.
type NotImplementedException struct {
	Message string
}

func (e *NotImplementedException) Error() string { return e.Message }
func (e *NotImplementedException) Status() int   { return 501 }
func (e *NotImplementedException) GlobalErrorResponse() ApiGlobalErrorResponse {
	msg := e.Message
	if msg == "" {
		msg = "This feature is not implemented."
	}
	return NewGlobalErrorResponse(501, "validation.msg.not.implemented", msg, msg,
		[]ApiParameterError{GeneralError("validation.msg.not.implemented", msg)})
}

// MethodNotAllowedException mirrors InvalidInstanceTypeMethodException (HTTP 405).
type MethodNotAllowedException struct {
	Message string
}

func (e *MethodNotAllowedException) Error() string { return e.Message }
func (e *MethodNotAllowedException) Status() int   { return 405 }
func (e *MethodNotAllowedException) GlobalErrorResponse() ApiGlobalErrorResponse {
	msg := e.Message
	if msg == "" {
		msg = "Method not allowed for this instance type."
	}
	return NewGlobalErrorResponse(405, "error.msg.invalid.instance.type", msg, msg,
		[]ApiParameterError{GeneralError("error.msg.invalid.instance.type", msg)})
}

// ToHTTPError extracts a translated Fineract exception from an error chain.
func ToHTTPError(err error) (HTTPError, bool) {
	if err == nil {
		return nil, false
	}
	var he HTTPError
	if errors.As(err, &he) {
		return he, true
	}
	return nil, false
}
