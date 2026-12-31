package coreexception

// GeneralPlatformDomainRuleException is thrown when a valid API request ends up
// violating some domain rule.
type GeneralPlatformDomainRuleException struct {
	*AbstractPlatformDomainRuleException
}

func NewGeneralPlatformDomainRuleException(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *GeneralPlatformDomainRuleException {
	return &GeneralPlatformDomainRuleException{
		AbstractPlatformDomainRuleException: NewAbstractPlatformDomainRuleException(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...),
	}
}
