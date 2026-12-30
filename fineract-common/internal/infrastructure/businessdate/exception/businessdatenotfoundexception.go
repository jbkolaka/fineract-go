package exception

import (
	"fmt"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

type BusinessDateNotFoundException struct {
	Code    string
	Message string
	Type    string
	Cause   error
}

func BusinessDateNotExist(dateType string, cause error) *BusinessDateNotFoundException {
	return &BusinessDateNotFoundException{
		Code: "error.msg.businessdate.type.not.exist", Type: dateType, Cause: cause,
		Message: fmt.Sprintf("Business date with type `%s` does not exist.", dateType),
	}
}

func BusinessDateNotFound(dateType string) *BusinessDateNotFoundException {
	return &BusinessDateNotFoundException{
		Code: "error.msg.businessdate.not.found", Type: dateType,
		Message: fmt.Sprintf("Business date with type `%s` is not found.", dateType),
	}
}

func (e *BusinessDateNotFoundException) Error() string { return e.Message }
func (e *BusinessDateNotFoundException) Unwrap() error { return e.Cause }
func (e *BusinessDateNotFoundException) Status() int   { return 404 }
func (e *BusinessDateNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(404, e.Code, e.Message, e.Message,
		[]core.ApiParameterError{core.GeneralError(e.Code, e.Message, e.Type)})
}
