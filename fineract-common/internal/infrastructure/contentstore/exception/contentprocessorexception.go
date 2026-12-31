package exception

import (
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// ContentProcessorException is thrown when content processing fails.
type ContentProcessorException struct {
	*coreexception.AbstractPlatformException
}

func NewContentProcessorException(message string) *ContentProcessorException {
	return &ContentProcessorException{
		AbstractPlatformException: coreexception.NewAbstractPlatformException(
			"error.msg.content.processor",
			message,
		),
	}
}

func NewContentProcessorExceptionFromError(e error) *ContentProcessorException {
	return &ContentProcessorException{
		AbstractPlatformException: coreexception.NewAbstractPlatformExceptionWithCause(
			"error.msg.content.processor",
			e.Error(),
			e,
		),
	}
}
