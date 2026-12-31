package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// JpaOptimisticLockExceptionMapper maps JpaOptimisticLockingFailureException to
// a 409 response.
type JpaOptimisticLockExceptionMapper struct{}

func NewJpaOptimisticLockExceptionMapper() *JpaOptimisticLockExceptionMapper {
	return &JpaOptimisticLockExceptionMapper{}
}

func (m *JpaOptimisticLockExceptionMapper) ToResponse(exception error) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	dataIntegrityError := coredata.APIGlobalErrorResponseConflict("optimistic lock", "unknown")
	return NewResponse(http.StatusConflict, dataIntegrityError)
}

func (m *JpaOptimisticLockExceptionMapper) ErrorCode() int {
	return 4019
}
