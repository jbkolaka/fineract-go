package exception

import (
	"fmt"

	core "github.com/jbkolaka/fineract-go/fineract-common/core"
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

type InvalidJsonException = core.InvalidJsonException

func NewInvalidJSONException() error {
	return &core.InvalidJsonException{}
}

type PlatformAPIDataValidationException struct {
	Errors []*coredata.APIParameterError
}

func NewPlatformAPIDataValidationException(errs []*coredata.APIParameterError) *PlatformAPIDataValidationException {
	return &PlatformAPIDataValidationException{Errors: errs}
}

func (e *PlatformAPIDataValidationException) Error() string { return "validation errors exist" }
func (e *PlatformAPIDataValidationException) Status() int   { return 400 }
func (e *PlatformAPIDataValidationException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	errs := make([]core.ApiParameterError, 0, len(e.Errors))
	for _, err := range e.Errors {
		if err != nil {
			errs = append(errs, *err)
		}
	}
	return core.NewGlobalErrorResponse(400, "validation.msg.validation.errors.exist",
		"Validation errors exist.", "Validation errors exist.", errs)
}

type AbstractPlatformResourceNotFoundException struct {
	Code    string
	Message string
	Args    []any
	Cause   error
}

func NewAbstractPlatformResourceNotFoundException(code, message string, args ...any) *AbstractPlatformResourceNotFoundException {
	exc := &AbstractPlatformResourceNotFoundException{Code: code, Message: message}
	for _, arg := range args {
		if err, ok := arg.(error); ok {
			exc.Cause = err
			continue
		}
		exc.Args = append(exc.Args, arg)
	}
	return exc
}

func (e *AbstractPlatformResourceNotFoundException) Error() string {
	return e.Message
}

func (e *AbstractPlatformResourceNotFoundException) Unwrap() error {
	return e.Cause
}

func (e *AbstractPlatformResourceNotFoundException) Status() int { return 404 }

func (e *AbstractPlatformResourceNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(404, e.Code, e.Message, e.Message,
		[]core.ApiParameterError{core.GeneralError(e.Code, e.Message, e.Args...)})
}

type PlatformDataIntegrityException struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	ParameterName            string
	Args                     []any
}

func NewPlatformDataIntegrityException(code, message, parameterName string, args ...any) *PlatformDataIntegrityException {
	return &PlatformDataIntegrityException{
		GlobalisationMessageCode: code,
		DefaultUserMessage:       message,
		ParameterName:            parameterName,
		Args:                     args,
	}
}

func (e *PlatformDataIntegrityException) Error() string { return e.DefaultUserMessage }
func (e *PlatformDataIntegrityException) Status() int   { return 403 }
func (e *PlatformDataIntegrityException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(403, e.GlobalisationMessageCode, e.DefaultUserMessage,
		e.DefaultUserMessage,
		[]core.ApiParameterError{core.ParameterError(e.GlobalisationMessageCode, e.DefaultUserMessage, e.ParameterName, e.Args...)})
}

// ErrorHandlerGetMappable translates a persistence/data-integrity error into a
// platform error. The original error is reported in the developer message.
func ErrorHandlerGetMappable(cause error, code, message string) error {
	if cause == nil {
		return NewPlatformDataIntegrityException(code, message, "id")
	}
	if err, ok := cause.(*PlatformDataIntegrityException); ok {
		return err
	}
	if he, ok := core.ToHTTPError(cause); ok {
		return he
	}
	return NewPlatformDataIntegrityException(code, fmt.Sprintf("%s: %v", message, cause), "id")
}
