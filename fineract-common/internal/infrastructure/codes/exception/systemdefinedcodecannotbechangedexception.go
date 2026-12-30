package exception

import (
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// SystemDefinedCodeCannotBeChangedException is thrown when someone attempts to
// update or delete a system defined code.
type SystemDefinedCodeCannotBeChangedException struct {
	*coreexception.AbstractPlatformDomainRuleException
}

func NewSystemDefinedCodeCannotBeChangedException() *SystemDefinedCodeCannotBeChangedException {
	return &SystemDefinedCodeCannotBeChangedException{
		AbstractPlatformDomainRuleException: coreexception.NewAbstractPlatformDomainRuleException(
			"error.msg.code.systemdefined",
			"This code is system defined and cannot be modified or deleted.",
		),
	}
}
