package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// JsonPathExceptionMapper maps JsonPathException to a 400 response.
type JsonPathExceptionMapper struct{}

func NewJsonPathExceptionMapper() *JsonPathExceptionMapper {
	return &JsonPathExceptionMapper{}
}

func (m *JsonPathExceptionMapper) ToResponse(exception error) Response {
	globalisationMessageCode := "error.msg.invalid.json.path"
	defaultUserMessage := "The referenced JSON path is invalid."
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	error := coredata.APIParameterErrorGeneralError(globalisationMessageCode, defaultUserMessage)
	return NewResponse(http.StatusBadRequest, error)
}

func (m *JsonPathExceptionMapper) ErrorCode() int {
	return 4000
}
