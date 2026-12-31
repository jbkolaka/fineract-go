package coreexception

// ResourceNotFoundException is thrown when a resource is not found.
type ResourceNotFoundException struct {
	*AbstractPlatformResourceNotFoundException
}

func NewResourceNotFoundException(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs []interface{}) *ResourceNotFoundException {
	return &ResourceNotFoundException{
		AbstractPlatformResourceNotFoundException: NewAbstractPlatformResourceNotFoundException(
			globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...),
	}
}

func NewResourceNotFoundExceptionDefault() *ResourceNotFoundException {
	return &ResourceNotFoundException{
		AbstractPlatformResourceNotFoundException: NewAbstractPlatformResourceNotFoundException("", ""),
	}
}

func NewResourceNotFoundExceptionWithCause(cause error) *ResourceNotFoundException {
	return &ResourceNotFoundException{
		AbstractPlatformResourceNotFoundException: newAbstractPlatformResourceNotFoundExceptionWithCause("", "", cause),
	}
}
