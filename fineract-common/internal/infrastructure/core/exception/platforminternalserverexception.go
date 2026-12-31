package coreexception

// PlatformInternalServerException is thrown when unexpected server side errors
// happen.
type PlatformInternalServerException struct {
	*AbstractPlatformException
}

func NewPlatformInternalServerException(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *PlatformInternalServerException {
	return &PlatformInternalServerException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithArgs(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...),
	}
}
