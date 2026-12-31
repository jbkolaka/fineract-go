package data

// APIErrorMessageArg is a single argument of an API error message.
type APIErrorMessageArg struct {
	// Value is the actual value of the parameter (if any) as passed to the API.
	Value interface{} `json:"value"`
}

func NewAPIErrorMessageArg(value interface{}) *APIErrorMessageArg {
	return &APIErrorMessageArg{Value: value}
}

// APIErrorMessageArgFrom creates an APIErrorMessageArg for the given value.
func APIErrorMessageArgFrom(object interface{}) *APIErrorMessageArg {
	return &APIErrorMessageArg{Value: object}
}
