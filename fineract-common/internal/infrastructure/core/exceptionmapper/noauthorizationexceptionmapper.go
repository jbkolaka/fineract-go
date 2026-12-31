package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// NoAuthorizationExceptionMapper maps NoAuthorizationException to a 403 response.
//
// The NoAuthorizationException is thrown on platform when an attempt is made to
// use functionality for which the user does not have sufficient privileges.
type NoAuthorizationExceptionMapper struct{}

func NewNoAuthorizationExceptionMapper() *NoAuthorizationExceptionMapper {
	return &NoAuthorizationExceptionMapper{}
}

func (m *NoAuthorizationExceptionMapper) ToResponse(exception error) Response {
	// Status code 403 really reads as: "Authenticated - but not authorized"
	defaultUserMessage := exception.Error()
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	return NewResponse(http.StatusForbidden, coredata.APIGlobalErrorResponseUnauthorized(defaultUserMessage))
}
