package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// InvalidTenantIdentifierExceptionMapper maps InvalidTenantIdentifierException
// to a 401 response.
type InvalidTenantIdentifierExceptionMapper struct{}

func NewInvalidTenantIdentifierExceptionMapper() *InvalidTenantIdentifierExceptionMapper {
	return &InvalidTenantIdentifierExceptionMapper{}
}

func (m *InvalidTenantIdentifierExceptionMapper) ToResponse(exception error) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	return NewResponse(http.StatusUnauthorized, coredata.APIGlobalErrorResponseInvalidTenantIdentifier())
}
