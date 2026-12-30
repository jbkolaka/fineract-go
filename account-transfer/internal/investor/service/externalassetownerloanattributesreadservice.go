package service

import (
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
)

// ExternalAssetOwnerLoanAttributesReadService resolves and retrieves external
// asset owner loan attributes.
type ExternalAssetOwnerLoanAttributesReadService interface {
	// ResolveAttributeValue resolves an external asset owner attribute for a
	// loan. Once the loan has a loan-level copy, only the copy is consulted and
	// a key missing from it means default behaviour; otherwise the loan product
	// attribute applies.
	ResolveAttributeValue(loanID, loanProductID int64, attributeKey string) (*string, error)

	RetrieveLoanAttributes(loanID int64) (*investordata.ExternalAssetOwnerLoanAttributesData, error)
}
