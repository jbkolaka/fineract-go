package coreexception

// InvalidJSONException is thrown when invalid JSON is sent in the body of the
// request to the platform API.
type InvalidJSONException struct {
	cause error
}

func NewInvalidJSONException() *InvalidJSONException {
	return &InvalidJSONException{}
}

func NewInvalidJSONExceptionWithCause(cause error) *InvalidJSONException {
	return &InvalidJSONException{cause: cause}
}

func (e *InvalidJSONException) Error() string {
	if e.cause != nil {
		return "Invalid JSON: " + e.cause.Error()
	}
	return "Invalid JSON"
}

func (e *InvalidJSONException) Unwrap() error {
	return e.cause
}
