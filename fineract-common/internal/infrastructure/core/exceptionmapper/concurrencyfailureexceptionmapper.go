package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// ConcurrencyFailureExceptionMapper maps ConcurrencyFailureException to a 409
// response.
type ConcurrencyFailureExceptionMapper struct{}

func NewConcurrencyFailureExceptionMapper() *ConcurrencyFailureExceptionMapper {
	return &ConcurrencyFailureExceptionMapper{}
}

func (m *ConcurrencyFailureExceptionMapper) ToResponse(exception error) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	var typeName, identifier string
	if olex, ok := exception.(ObjectOptimisticLockingFailureException); ok {
		typeName = olex.PersistentClassName()
		if olex.Identifier() != nil {
			identifier = olex.Identifier().String()
		}
	} else {
		typeName = "lock"
	}
	dataIntegrityError := coredata.APIGlobalErrorResponseConflict(typeName, identifier)
	return NewResponse(http.StatusConflict, dataIntegrityError)
}

func (m *ConcurrencyFailureExceptionMapper) ErrorCode() int {
	return 4009
}
