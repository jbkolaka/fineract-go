package coreexception

// PlatformServiceUnavailableException is thrown when a service is unavailable.
type PlatformServiceUnavailableException struct {
	*AbstractPlatformServiceUnavailableException
}

func NewPlatformServiceUnavailableException(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *PlatformServiceUnavailableException {
	return &PlatformServiceUnavailableException{
		AbstractPlatformServiceUnavailableException: NewAbstractPlatformServiceUnavailableException(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...),
	}
}
