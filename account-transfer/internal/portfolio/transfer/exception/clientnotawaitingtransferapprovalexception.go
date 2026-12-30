package exception

import "fmt"

type AbstractPlatformDomainRuleException struct {
	Code    string
	Message string
	Params  []interface{}
}

func NewAbstractPlatformDomainRuleException(code, message string, params ...interface{}) *AbstractPlatformDomainRuleException {
	return &AbstractPlatformDomainRuleException{Code: code, Message: message, Params: params}
}

func (e *AbstractPlatformDomainRuleException) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}
