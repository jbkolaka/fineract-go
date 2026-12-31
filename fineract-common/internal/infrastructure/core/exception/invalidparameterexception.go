package coreexception

type InvalidParameterException struct {
	cause error
}

func NewInvalidParameterException() *InvalidParameterException {
	return &InvalidParameterException{}
}

func (e *InvalidParameterException) Error() string { return "Invalid parameter" }
func (e *InvalidParameterException) Unwrap() error { return e.cause }
