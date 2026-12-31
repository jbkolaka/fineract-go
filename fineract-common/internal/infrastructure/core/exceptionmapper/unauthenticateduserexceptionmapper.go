package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// UnAuthenticatedUserExceptionMapper maps UnAuthenticatedUserException to a 401
// response.
type UnAuthenticatedUserExceptionMapper struct{}

func NewUnAuthenticatedUserExceptionMapper() *UnAuthenticatedUserExceptionMapper {
	return &UnAuthenticatedUserExceptionMapper{}
}

func (m *UnAuthenticatedUserExceptionMapper) ToResponse(exception error) Response {
	// Status code 401 really reads as: "Unauthenticated"
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	return NewResponse(http.StatusUnauthorized, coredata.APIGlobalErrorResponseUnauthenticated())
}
