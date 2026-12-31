package exceptionmapper

import (
	"log"
	"net/http"

	commexception "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/exception"
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// UnsupportedCommandExceptionMapper maps UnsupportedCommandException to a 400
// response.
type UnsupportedCommandExceptionMapper struct{}

func NewUnsupportedCommandExceptionMapper() *UnsupportedCommandExceptionMapper {
	return &UnsupportedCommandExceptionMapper{}
}

func (m *UnsupportedCommandExceptionMapper) ToResponse(exception *commexception.UnsupportedCommandException) Response {
	validationErrorCode := "error.msg.command.unsupported"
	message := exception.Error()
	defaultEnglishMessage := "The command " + exception.UnsupportedCommandName() + " is not supported."
	if message != "" {
		defaultEnglishMessage += " " + message
	}
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	error := coredata.APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage,
		exception.UnsupportedCommandName(), exception.UnsupportedCommandName())

	errors := []*coredata.APIParameterError{error}

	invalidParameterError := coredata.APIGlobalErrorResponseBadClientRequest(
		"validation.msg.validation.errors.exist", "Validation errors exist.", errors)

	return NewResponse(http.StatusBadRequest, invalidParameterError)
}
