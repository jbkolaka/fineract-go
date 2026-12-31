package coreexception

// UnrecognizedQueryParamException is thrown when an unrecognized query parameter
// value is provided.
type UnrecognizedQueryParamException struct {
	QueryParamKey   string
	QueryParamValue string
	SupportedParams []interface{}
}

func NewUnrecognizedQueryParamException(queryParamKey, queryParamValue string, supportedParams ...interface{}) *UnrecognizedQueryParamException {
	return &UnrecognizedQueryParamException{
		QueryParamKey:   queryParamKey,
		QueryParamValue: queryParamValue,
		SupportedParams: supportedParams,
	}
}

func (e *UnrecognizedQueryParamException) Error() string {
	return "Unrecognized query parameter: " + e.QueryParamKey + "=" + e.QueryParamValue
}

func (e *UnrecognizedQueryParamException) GetQueryParamKey() string {
	return e.QueryParamKey
}

func (e *UnrecognizedQueryParamException) GetQueryParamValue() string {
	return e.QueryParamValue
}

func (e *UnrecognizedQueryParamException) GetSupportedParams() []interface{} {
	return e.SupportedParams
}
