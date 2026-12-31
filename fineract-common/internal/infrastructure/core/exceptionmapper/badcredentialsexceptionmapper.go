package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// BadCredentialsExceptionMapper maps BadCredentialsException to a 401 response.
type BadCredentialsExceptionMapper struct{}

func NewBadCredentialsExceptionMapper() *BadCredentialsExceptionMapper {
	return &BadCredentialsExceptionMapper{}
}

func (m *BadCredentialsExceptionMapper) ToResponse(exception error) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	return NewResponse(http.StatusUnauthorized, coredata.APIGlobalErrorResponseUnauthenticated())
}
