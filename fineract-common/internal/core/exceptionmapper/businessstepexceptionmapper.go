package exceptionmapper

import (
	"net/http"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func MapBusinessStepException(message string) (int, core.ApiParameterError) {
	const code = "error.msg.invalid.request.body"
	return http.StatusBadRequest, core.ParameterError(code, message, "stepName")
}
