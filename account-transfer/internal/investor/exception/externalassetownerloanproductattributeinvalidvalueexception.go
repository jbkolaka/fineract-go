package exception

import exception "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/exception"

// ExternalAssetOwnerLoanProductAttributeInvalidValueException is thrown when
// an attribute value is invalid for the given attribute key.
type ExternalAssetOwnerLoanProductAttributeInvalidValueException struct {
	*exception.AbstractPlatformDomainRuleException
}

const externalAssetOwnerLoanProductAttributeInvalidValueErrorCode = "error.msg.externalAssetOwnerLoanProductAttribute.invalidAttributeValue"

func NewExternalAssetOwnerLoanProductAttributeInvalidValueException(attributeKey string) *ExternalAssetOwnerLoanProductAttributeInvalidValueException {
	return &ExternalAssetOwnerLoanProductAttributeInvalidValueException{
		AbstractPlatformDomainRuleException: exception.NewAbstractPlatformDomainRuleException(
			externalAssetOwnerLoanProductAttributeInvalidValueErrorCode,
			"The given attribute value is not valid for the attribute key: "+attributeKey+".",
			attributeKey,
		),
	}
}
