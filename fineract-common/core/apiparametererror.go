package core

import (
	"fmt"
	"time"
)

// ApiParameterError mirrors org.apache.fineract.infrastructure.core.data.ApiParameterError.
type ApiParameterError struct {
	DeveloperMessage             string `json:"developerMessage"`
	DefaultUserMessage           string `json:"defaultUserMessage"`
	UserMessageGlobalisationCode string `json:"userMessageGlobalisationCode"`
	ParameterName                string `json:"parameterName"`
	Value                        any    `json:"value,omitempty"`
	Args                         []any  `json:"args,omitempty"`
}

func formatArg(arg any) any {
	if d, ok := arg.(time.Time); ok {
		return d.Format("2006-01-02")
	}
	return arg
}

func formatArgs(args []any) []any {
	if len(args) == 0 {
		return nil
	}
	out := make([]any, 0, len(args))
	for _, a := range args {
		out = append(out, formatArg(a))
	}
	return out
}

func GeneralError(code, message string, args ...any) ApiParameterError {
	return ApiParameterError{
		DeveloperMessage:             message,
		DefaultUserMessage:           message,
		UserMessageGlobalisationCode: code,
		ParameterName:                "id",
		Args:                         formatArgs(args),
	}
}

func ResourceIdentifierNotFoundError(code, message string, args ...any) ApiParameterError {
	return GeneralError(code, message, args...)
}

func ParameterError(code, message, parameterName string, args ...any) ApiParameterError {
	return ApiParameterError{
		DeveloperMessage:             message,
		DefaultUserMessage:           message,
		UserMessageGlobalisationCode: code,
		ParameterName:                parameterName,
		Args:                         formatArgs(args),
	}
}

func ParameterErrorWithValue(code, message, parameterName, value string, args ...any) ApiParameterError {
	e := ParameterError(code, message, parameterName, args...)
	e.Value = value
	return e
}

func (e ApiParameterError) Error() string {
	return fmt.Sprintf("%s (%s): %s", e.UserMessageGlobalisationCode, e.ParameterName, e.DefaultUserMessage)
}

// ApiGlobalErrorResponse mirrors org.apache.fineract.infrastructure.core.data.ApiGlobalErrorResponse.
type ApiGlobalErrorResponse struct {
	DeveloperMessage             string              `json:"developerMessage"`
	HTTPStatusCode               string              `json:"httpStatusCode"`
	DefaultUserMessage           string              `json:"defaultUserMessage"`
	UserMessageGlobalisationCode string              `json:"userMessageGlobalisationCode"`
	Errors                       []ApiParameterError `json:"errors,omitempty"`
}

func NewGlobalErrorResponse(status int, code, developerMessage, defaultUserMessage string, errors []ApiParameterError) ApiGlobalErrorResponse {
	return ApiGlobalErrorResponse{
		DeveloperMessage:             developerMessage,
		HTTPStatusCode:               fmt.Sprintf("%d", status),
		DefaultUserMessage:           defaultUserMessage,
		UserMessageGlobalisationCode: code,
		Errors:                       errors,
	}
}

func (r ApiGlobalErrorResponse) Error() string {
	return fmt.Sprintf("%s: %s", r.UserMessageGlobalisationCode, r.DefaultUserMessage)
}

// Status maps the Fineract exception family to the HTTP status used by its ExceptionMapper.
func (r ApiGlobalErrorResponse) Status() int {
	switch r.UserMessageGlobalisationCode {
	case "error.msg.not.authenticated", "error.msg.invalid.tenant.identifier":
		return 401
	case "error.msg.invalid.instance.type":
		return 405
	case "validation.msg.not.implemented":
		return 501
	case "error.msg.platform.service.conflict":
		return 409
	case "validation.msg.domain.rule.violation", "error.msg.not.authorized", "error.msg.data.integrity.issue":
		return 403
	default:
		return 400
	}
}
