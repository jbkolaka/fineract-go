package coreexception

// PlatformRequestBodyItemLimitValidationException is thrown when a request body
// exceeds the item limit.
type PlatformRequestBodyItemLimitValidationException struct {
	message string
}

func NewPlatformRequestBodyItemLimitValidationException(message string) *PlatformRequestBodyItemLimitValidationException {
	return &PlatformRequestBodyItemLimitValidationException{message: message}
}

func (e *PlatformRequestBodyItemLimitValidationException) Error() string {
	return e.message
}
