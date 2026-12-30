package exceptionmapper

import (
	"net/http"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func MapBusinessStepNotBelongsToJobException() (int, core.ApiParameterError) {
	const code = "error.msg.invalid.request.body"
	const message = "One of the provided Business Steps does not belong to the provided Job Name."
	return http.StatusBadRequest, core.GeneralError(code, message)
}
