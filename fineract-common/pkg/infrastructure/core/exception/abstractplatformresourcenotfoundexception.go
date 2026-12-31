package coreexception

import core "github.com/jbkolaka/fineract-go/fineract-common/core"

// AbstractPlatformResourceNotFoundException is thrown when resources that are
// queried for are not found.
type AbstractPlatformResourceNotFoundException struct {
	*AbstractPlatformException
}

func NewAbstractPlatformResourceNotFoundException(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *AbstractPlatformResourceNotFoundException {
	return &AbstractPlatformResourceNotFoundException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithArgs(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...),
	}
}

func newAbstractPlatformResourceNotFoundExceptionWithCause(globalisationMessageCode, defaultUserMessage string, cause error) *AbstractPlatformResourceNotFoundException {
	return &AbstractPlatformResourceNotFoundException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithCause(globalisationMessageCode, defaultUserMessage, cause),
	}
}

func (e *AbstractPlatformResourceNotFoundException) Status() int { return 404 }

func (e *AbstractPlatformResourceNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(404, e.GlobalisationMessageCode, e.DefaultUserMessage, e.DefaultUserMessage,
		[]core.ApiParameterError{core.GeneralError(e.GlobalisationMessageCode, e.DefaultUserMessage, e.DefaultUserMessageArgs...)})
}
