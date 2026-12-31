package exception

import (
	"net/http"
	"strconv"

	exception "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/exception"
)

// ExternalAssetOwnerLoanProductAttributeNotFoundException is thrown when a
// loan product attribute with the given id is not found.
type ExternalAssetOwnerLoanProductAttributeNotFoundException struct {
	*exception.AbstractPlatformResourceNotFoundException
}

const externalAssetOwnerLoanProductAttributeNotFoundErrorCode = "error.msg.externalAssetOwnerLoanProductAttribute.nonExistentAttribute"

func NewExternalAssetOwnerLoanProductAttributeNotFoundException(attributeID int64) *ExternalAssetOwnerLoanProductAttributeNotFoundException {
	return &ExternalAssetOwnerLoanProductAttributeNotFoundException{
		AbstractPlatformResourceNotFoundException: exception.NewAbstractPlatformResourceNotFoundException(
			externalAssetOwnerLoanProductAttributeNotFoundErrorCode,
			"Loan product attribute with id "+strconv.FormatInt(attributeID, 10)+" was not found",
			http.StatusNotFound,
		),
	}
}
