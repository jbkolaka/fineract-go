package exceptionmapper

import (
	"net/http"
	"testing"
)

func TestMapBusinessStepException(t *testing.T) {
	status, parameter := MapBusinessStepException("Unknown step")
	if status != http.StatusBadRequest || parameter.ParameterName != "stepName" ||
		parameter.UserMessageGlobalisationCode != "error.msg.invalid.request.body" ||
		parameter.DefaultUserMessage != "Unknown step" {
		t.Fatalf("unexpected business-step mapping: status=%d error=%#v", status, parameter)
	}

	status, parameter = MapBusinessStepNotBelongsToJobException()
	if status != http.StatusBadRequest || parameter.ParameterName != "id" ||
		parameter.DefaultUserMessage != "One of the provided Business Steps does not belong to the provided Job Name." {
		t.Fatalf("unexpected step/job mapping: status=%d error=%#v", status, parameter)
	}
}
