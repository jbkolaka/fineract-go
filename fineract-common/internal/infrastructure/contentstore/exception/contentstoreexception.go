package exception

import (
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// ContentStoreException is thrown when a content store operation fails.
type ContentStoreException struct {
	*coreexception.AbstractPlatformException
}

func NewContentStoreException(e error) *ContentStoreException {
	return &ContentStoreException{
		AbstractPlatformException: coreexception.NewAbstractPlatformExceptionWithCause(
			"error.msg.content.store",
			e.Error(),
			e,
		),
	}
}
