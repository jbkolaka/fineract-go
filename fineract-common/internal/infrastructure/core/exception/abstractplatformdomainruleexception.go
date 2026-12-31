package coreexception

import core "github.com/jbkolaka/fineract-go/fineract-common/core"

// AbstractPlatformDomainRuleException is thrown when a valid API request ends up
// violating some domain rule.
type AbstractPlatformDomainRuleException struct {
	*AbstractPlatformException
}

func NewAbstractPlatformDomainRuleException(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *AbstractPlatformDomainRuleException {
	return &AbstractPlatformDomainRuleException{
		AbstractPlatformException: NewAbstractPlatformExceptionWithArgs(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...),
	}
}

func (e *AbstractPlatformDomainRuleException) Status() int { return 403 }

func (e *AbstractPlatformDomainRuleException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(403, "validation.msg.domain.rule.violation",
		"Request was understood but caused a domain rule violation.",
		"Errors contain reason for domain rule violation.",
		[]core.ApiParameterError{core.GeneralError(e.GlobalisationMessageCode, e.DefaultUserMessage, e.DefaultUserMessageArgs...)})
}
