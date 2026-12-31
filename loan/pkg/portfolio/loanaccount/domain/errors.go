package domain

import "github.com/jbkolaka/fineract-go/fineract-common/core"

// NotImplementedError maps unsupported loan features to HTTP 501.
type NotImplementedError struct {
	Message string
}

func (e *NotImplementedError) Error() string { return e.Message }
func (e *NotImplementedError) Status() int   { return 501 }
func (e *NotImplementedError) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(501, "validation.msg.not.implemented", e.Message, e.Message, nil)
}
