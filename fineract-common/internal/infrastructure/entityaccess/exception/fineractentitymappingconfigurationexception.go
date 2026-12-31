package exception

type AbstractPlatformDomainRuleError struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	DefaultUserMessageArgs   []any
}

func (e *AbstractPlatformDomainRuleError) Error() string {
	return e.DefaultUserMessage
}

type FineractEntityMappingConfigurationError struct {
	AbstractPlatformDomainRuleError
}

func NewFineractEntityMappingConfigurationError() *FineractEntityMappingConfigurationError {
	return &FineractEntityMappingConfigurationError{
		AbstractPlatformDomainRuleError: AbstractPlatformDomainRuleError{
			GlobalisationMessageCode: "error.msg.entityaccess.config",
			DefaultUserMessage:       "Error while getting entity maping configuration ",
		},
	}
}
