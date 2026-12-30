package exception

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

type BusinessDateActionException struct {
	ViolationCode string
	Message       string
}

func (e *BusinessDateActionException) Error() string { return e.Message }
func (e *BusinessDateActionException) Status() int   { return 403 }
func (e *BusinessDateActionException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(403, "validation.msg.domain.rule.violation",
		"Request was understood but caused a domain rule violation.",
		"Errors contain reason for domain rule violation.",
		[]core.ApiParameterError{core.GeneralError(e.ViolationCode, e.Message, e.ViolationCode)})
}
