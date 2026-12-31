package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// PlatformDomainRuleExceptionMapper maps AbstractPlatformDomainRuleException to
// a 403 response.
type PlatformDomainRuleExceptionMapper struct{}

func NewPlatformDomainRuleExceptionMapper() *PlatformDomainRuleExceptionMapper {
	return &PlatformDomainRuleExceptionMapper{}
}

func (m *PlatformDomainRuleExceptionMapper) ToResponse(exception *coreexception.AbstractPlatformDomainRuleException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	notFoundErrorResponse := coredata.APIGlobalErrorResponseDomainRuleViolation(
		exception.GlobalisationMessageCode, exception.DefaultUserMessage, exception.DefaultUserMessageArgs...)
	// request understood but not carried out due to it violating some
	// domain/business logic
	return NewResponse(http.StatusForbidden, notFoundErrorResponse)
}

func (m *PlatformDomainRuleExceptionMapper) ErrorCode() int {
	return 9999
}
