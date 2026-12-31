package exception

import exception "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/exception"

// ExternalAssetOwnerLoanProductAttributesException is a general exception for
// loan product attribute operations.
type ExternalAssetOwnerLoanProductAttributesException struct {
	*exception.AbstractPlatformDomainRuleException
}

const externalAssetOwnerLoanProductAttributesErrorCode = "error.msg.externalAssetOwnerLoanProductAttributes.general"

func NewExternalAssetOwnerLoanProductAttributesException(errorMessage string) *ExternalAssetOwnerLoanProductAttributesException {
	return &ExternalAssetOwnerLoanProductAttributesException{
		AbstractPlatformDomainRuleException: exception.NewAbstractPlatformDomainRuleException(
			externalAssetOwnerLoanProductAttributesErrorCode,
			errorMessage,
		),
	}
}
