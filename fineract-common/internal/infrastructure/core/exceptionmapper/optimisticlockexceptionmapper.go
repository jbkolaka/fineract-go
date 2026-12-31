package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// OptimisticLockExceptionMapper maps OptimisticLockException to a 409 response.
type OptimisticLockExceptionMapper struct{}

func NewOptimisticLockExceptionMapper() *OptimisticLockExceptionMapper {
	return &OptimisticLockExceptionMapper{}
}

func (m *OptimisticLockExceptionMapper) ToResponse(exception error) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	typeName := "unknown"
	if query := optimisticLockQuery(exception); query != nil {
		typeName = "query"
	}
	identifier := "unknown"
	dataIntegrityError := coredata.APIGlobalErrorResponseConflict(typeName, identifier)
	return NewResponse(http.StatusConflict, dataIntegrityError)
}

func (m *OptimisticLockExceptionMapper) ErrorCode() int {
	return 4019
}
