package exception

import (
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// ContentDetectorException is thrown when content detection fails.
type ContentDetectorException struct {
	*coreexception.AbstractPlatformException
}

func NewContentDetectorException(e error) *ContentDetectorException {
	return &ContentDetectorException{
		AbstractPlatformException: coreexception.NewAbstractPlatformExceptionWithCause(
			"error.msg.content.detector",
			e.Error(),
			e,
		),
	}
}
