package exception

import exception "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/exception"

// ExternalAssetOwnerDuplicateException is thrown when an external asset owner
// with the given external id already exists.
type ExternalAssetOwnerDuplicateException struct {
	*exception.AbstractPlatformDomainRuleException
}

func NewExternalAssetOwnerDuplicateException(externalID string) *ExternalAssetOwnerDuplicateException {
	return &ExternalAssetOwnerDuplicateException{
		AbstractPlatformDomainRuleException: exception.NewAbstractPlatformDomainRuleException(
			"error.msg.provided.external.id.already.exists",
			"Provided external id already exists with Id "+externalID,
		),
	}
}
