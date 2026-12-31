package exception

type ForcePasswordResetError struct {
	AbstractPlatformDomainRuleError
}

func NewForcePasswordResetError() *ForcePasswordResetError {
	return &ForcePasswordResetError{
		AbstractPlatformDomainRuleError: AbstractPlatformDomainRuleError{
			GlobalisationMessageCode: "error.msg.password.reset.days.value.must.be.greater.than.zero",
			DefaultUserMessage:       "For enabling 'Force Password Reset Days' configuration , the value (number of days after which a user is forced to reset his password) must be set to a number greater than 0.",
		},
	}
}
