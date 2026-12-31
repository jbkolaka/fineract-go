package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// JobIsNotFoundOrNotEnabledExceptionMapper maps JobIsNotFoundOrNotEnabledException
// to a 403 response.
type JobIsNotFoundOrNotEnabledExceptionMapper struct{}

func NewJobIsNotFoundOrNotEnabledExceptionMapper() *JobIsNotFoundOrNotEnabledExceptionMapper {
	return &JobIsNotFoundOrNotEnabledExceptionMapper{}
}

func (m *JobIsNotFoundOrNotEnabledExceptionMapper) ToResponse(exception *coreexception.JobIsNotFoundOrNotEnabledException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	return NewResponse(http.StatusForbidden, coredata.APIGlobalErrorResponseJobIsDisabled(
		exception.GlobalisationMessageCode, exception.DefaultUserMessage))
}
