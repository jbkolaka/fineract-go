package coreexception

// AbstractPlatformServiceUnavailableException is thrown for cases such as
// 3rd-party external services that are not available.
type AbstractPlatformServiceUnavailableException struct {
	*AbstractPlatformException
}

func NewAbstractPlatformServiceUnavailableException(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *AbstractPlatformServiceUnavailableException {
	return &AbstractPlatformServiceUnavailableException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithArgs(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...),
	}
}
