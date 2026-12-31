package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// JakartaOptimisticLockExceptionMapper maps OptimisticLockException to a 409
// response.
type JakartaOptimisticLockExceptionMapper struct{}

func NewJakartaOptimisticLockExceptionMapper() *JakartaOptimisticLockExceptionMapper {
	return &JakartaOptimisticLockExceptionMapper{}
}

func (m *JakartaOptimisticLockExceptionMapper) ToResponse(exception error) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	dataIntegrityError := coredata.APIGlobalErrorResponseConflict("optimistic lock", "unknown")
	return NewResponse(http.StatusConflict, dataIntegrityError)
}

func (m *JakartaOptimisticLockExceptionMapper) ErrorCode() int {
	return 4019
}
