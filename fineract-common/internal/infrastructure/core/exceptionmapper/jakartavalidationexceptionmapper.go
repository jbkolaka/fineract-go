package exceptionmapper

import (
	"log"
	"net/http"
	"strings"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// JakartaValidationExceptionMapper maps ConstraintViolationException to a 400
// response.
type JakartaValidationExceptionMapper struct{}

func NewJakartaValidationExceptionMapper() *JakartaValidationExceptionMapper {
	return &JakartaValidationExceptionMapper{}
}

func (m *JakartaValidationExceptionMapper) ToResponse(exception ConstraintViolationException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	dataValidationErrorResponse := coredata.APIGlobalErrorResponseBadClientRequest(
		"validation.msg.validation.errors.exist", "Validation errors exist.", getAPIParameterErrors(exception))
	return NewResponse(http.StatusBadRequest, dataValidationErrorResponse)
}

func (m *JakartaValidationExceptionMapper) ErrorCode() int {
	return 2002
}

func getAPIParameterErrors(exception ConstraintViolationException) []*coredata.APIParameterError {
	errors := make([]*coredata.APIParameterError, 0, len(exception.ConstraintViolations()))
	for _, violation := range exception.ConstraintViolations() {
		messageTemplate := violation.MessageTemplate()
		messageKey := strings.ReplaceAll(strings.ReplaceAll(messageTemplate, "{", ""), "}", "")
		errors = append(errors, coredata.APIParameterErrorParameterErrorSimple(messageKey, violation.Message(), violation.PropertyPath()))
	}
	return errors
}
