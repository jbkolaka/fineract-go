package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// AccessDeniedExceptionMapper maps AccessDeniedException to a 403 response.
//
// The AccessDeniedException is thrown by spring security on platform when an
// attempt is made to use functionality for which the user does not have
// sufficient privileges.
type AccessDeniedExceptionMapper struct{}

func NewAccessDeniedExceptionMapper() *AccessDeniedExceptionMapper {
	return &AccessDeniedExceptionMapper{}
}

func (m *AccessDeniedExceptionMapper) ToResponse(exception error) Response {
	// Status code 403 really reads as: "Authenticated - but not authorized"
	defaultUserMessage := exception.Error()
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	return NewResponse(http.StatusForbidden, coredata.APIGlobalErrorResponseUnauthorized(defaultUserMessage))
}
