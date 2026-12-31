package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// JsonSyntaxExceptionMapper maps JsonSyntaxException to a 400 response.
type JsonSyntaxExceptionMapper struct{}

func NewJsonSyntaxExceptionMapper() *JsonSyntaxExceptionMapper {
	return &JsonSyntaxExceptionMapper{}
}

func (m *JsonSyntaxExceptionMapper) ToResponse(exception error) Response {
	globalisationMessageCode := "error.msg.invalid.request.body"
	defaultUserMessage := "The JSON syntax provided in the body of the request is invalid: " + exception.Error()
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	error := coredata.APIParameterErrorGeneralError(globalisationMessageCode, defaultUserMessage)
	return NewResponse(http.StatusBadRequest, error)
}
