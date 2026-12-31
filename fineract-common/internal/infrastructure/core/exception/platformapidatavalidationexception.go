package coreexception

import (
	core "github.com/jbkolaka/fineract-go/fineract-common/core"
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// PlatformAPIDataValidationException is thrown when there is a problem with an
// API request to the platform.
type PlatformAPIDataValidationException struct {
	*AbstractPlatformException
	Errors []*coredata.APIParameterError
}

// NewPlatformAPIDataValidationException accepts either a single slice of
// validation errors or the legacy (code, message, errors) form.
func NewPlatformAPIDataValidationException(args ...any) *PlatformAPIDataValidationException {
	code := "validation.msg.validation.errors.exist"
	message := "Validation errors exist."
	var errs []*coredata.APIParameterError
	switch len(args) {
	case 1:
		errs, _ = args[0].([]*coredata.APIParameterError)
	case 3:
		if s, ok := args[0].(string); ok {
			code = s
		}
		if s, ok := args[1].(string); ok {
			message = s
		}
		errs, _ = args[2].([]*coredata.APIParameterError)
	}
	return &PlatformAPIDataValidationException{
		AbstractPlatformException: NewAbstractPlatformException(code, message),
		Errors:                    errs,
	}
}

func NewPlatformAPIDataValidationExceptionWithCause(errors []*coredata.APIParameterError, cause error) *PlatformAPIDataValidationException {
	return &PlatformAPIDataValidationException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithCause(
			"validation.msg.validation.errors.exist", "Validation errors exist.", cause),
		Errors: errors,
	}
}

func NewPlatformAPIDataValidationExceptionWithCode(globalisationMessageCode, defaultUserMessage string, errors []*coredata.APIParameterError) *PlatformAPIDataValidationException {
	return &PlatformAPIDataValidationException{
		AbstractPlatformException: NewAbstractPlatformException(globalisationMessageCode, defaultUserMessage),
		Errors:                    errors,
	}
}

func NewPlatformAPIDataValidationExceptionWithCodeAndCause(globalisationMessageCode, defaultUserMessage string, errors []*coredata.APIParameterError, cause error) *PlatformAPIDataValidationException {
	return &PlatformAPIDataValidationException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithCause(globalisationMessageCode, defaultUserMessage, cause),
		Errors:                    errors,
	}
}

func NewPlatformAPIDataValidationExceptionWithParams(messageCode, userMessage, parameterName string, cause error, userMessageArgs ...interface{}) *PlatformAPIDataValidationException {
	return NewPlatformAPIDataValidationExceptionWithCodeAndCause(
		"validation.msg.validation.errors.exist", "Validation errors exist.",
		[]*coredata.APIParameterError{coredata.APIParameterErrorParameterErrorSimple(messageCode, userMessage, parameterName, userMessageArgs...)},
		cause)
}

func NewPlatformAPIDataValidationExceptionWithParamsNoCause(messageCode, userMessage, parameterName string, userMessageArgs ...interface{}) *PlatformAPIDataValidationException {
	return NewPlatformAPIDataValidationExceptionWithParams(messageCode, userMessage, parameterName, nil, userMessageArgs...)
}

func (e *PlatformAPIDataValidationException) Error() string {
	return "PlatformAPIDataValidationException{errors=" + formatErrors(e.Errors) + "}"
}

func (e *PlatformAPIDataValidationException) Status() int { return 400 }

func (e *PlatformAPIDataValidationException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	errs := make([]core.ApiParameterError, 0, len(e.Errors))
	for _, err := range e.Errors {
		if err != nil {
			errs = append(errs, *err)
		}
	}
	return core.NewGlobalErrorResponse(400, e.GlobalisationMessageCode, e.DefaultUserMessage, e.DefaultUserMessage, errs)
}

func formatErrors(errors []*coredata.APIParameterError) string {
	result := ""
	for _, err := range errors {
		if err != nil {
			result += err.DefaultUserMessage + "; "
		}
	}
	return result
}
