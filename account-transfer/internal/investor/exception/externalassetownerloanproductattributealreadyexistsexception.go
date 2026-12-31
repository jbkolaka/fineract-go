package exception

import (
	"net/http"

	exception "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/exception"
)

// ExternalAssetOwnerLoanProductAttributeAlreadyExistsException is thrown when
// a loan product attribute with the given key already exists.
type ExternalAssetOwnerLoanProductAttributeAlreadyExistsException struct {
	*exception.AbstractPlatformDomainRuleException
}

const externalAssetOwnerLoanProductAttributeExistsErrorCode = "error.msg.externalAssetOwnerLoanProductAttribute.exists"

func NewExternalAssetOwnerLoanProductAttributeAlreadyExistsException(errorMessage string) *ExternalAssetOwnerLoanProductAttributeAlreadyExistsException {
	return &ExternalAssetOwnerLoanProductAttributeAlreadyExistsException{
		AbstractPlatformDomainRuleException: exception.NewAbstractPlatformDomainRuleException(
			externalAssetOwnerLoanProductAttributeExistsErrorCode,
			errorMessage,
			http.StatusForbidden,
		),
	}
}
