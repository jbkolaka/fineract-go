package exception

type AbstractPlatformDomainRuleError struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	DefaultUserMessageArgs   []any
}

func (e *AbstractPlatformDomainRuleError) Error() string {
	return e.DefaultUserMessage
}

type AccessTokenInvalidIError struct {
	AbstractPlatformDomainRuleError
}

func NewAccessTokenInvalidIError() *AccessTokenInvalidIError {
	return &AccessTokenInvalidIError{
		AbstractPlatformDomainRuleError: AbstractPlatformDomainRuleError{
			GlobalisationMessageCode: "error.msg.twofactor.access.token.invalid",
			DefaultUserMessage:       "The provided access token is invalid",
		},
	}
}
