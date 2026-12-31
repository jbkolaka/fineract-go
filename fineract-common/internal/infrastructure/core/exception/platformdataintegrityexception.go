package coreexception

import core "github.com/jbkolaka/fineract-go/fineract-common/core"

// PlatformDataIntegrityException is thrown when data integrity problems happen
// due to state modifying actions.
type PlatformDataIntegrityException struct {
	*AbstractPlatformException
	ParameterName *string
}

func NewPlatformDataIntegrityException(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *PlatformDataIntegrityException {
	return &PlatformDataIntegrityException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithArgs(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...),
		ParameterName:             nil,
	}
}

func NewPlatformDataIntegrityExceptionWithParam(globalisationMessageCode, defaultUserMessage, parameterName string, defaultUserMessageArgs ...interface{}) *PlatformDataIntegrityException {
	return &PlatformDataIntegrityException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithArgs(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...),
		ParameterName:             &parameterName,
	}
}

func (e *PlatformDataIntegrityException) GetParameterName() *string {
	return e.ParameterName
}

func (e *PlatformDataIntegrityException) Status() int { return 403 }

func (e *PlatformDataIntegrityException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	parameterName := "id"
	if e.ParameterName != nil && *e.ParameterName != "" {
		parameterName = *e.ParameterName
	}
	return core.NewGlobalErrorResponse(403, e.GlobalisationMessageCode, e.DefaultUserMessage, e.DefaultUserMessage,
		[]core.ApiParameterError{core.ParameterError(e.GlobalisationMessageCode, e.DefaultUserMessage, parameterName, e.DefaultUserMessageArgs...)})
}
