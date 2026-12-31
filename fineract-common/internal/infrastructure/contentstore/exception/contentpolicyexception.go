package exception

import (
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// ContentPolicyException is thrown when content violates a policy.
type ContentPolicyException struct {
	*coreexception.AbstractPlatformException
}

func NewContentPolicyException(message string) *ContentPolicyException {
	return &ContentPolicyException{
		AbstractPlatformException: coreexception.NewAbstractPlatformException(
			"error.msg.content.policy",
			message,
		),
	}
}
