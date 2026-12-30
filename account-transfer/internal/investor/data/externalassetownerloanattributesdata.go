package data

// ExternalAssetOwnerLoanAttributesData holds the loan-level copy of the external
// asset owner loan product attributes for a single loan.
type ExternalAssetOwnerLoanAttributesData struct {
	LoanID               int64                                 `json:"loanId"`
	LoanExternalID       string                                `json:"loanExternalId"`
	HasLoanLevelCopy     bool                                  `json:"hasLoanLevelCopy"`
	CopiedFromTransferID *int64                                `json:"copiedFromTransferId"`
	Attributes           []ExternalAssetOwnerLoanAttributeData `json:"attributes"`
}

// ExternalAssetOwnerLoanAttributeData is a single attribute key/value pair in
// the loan-level copy.
type ExternalAssetOwnerLoanAttributeData struct {
	AttributeKey   string `json:"attributeKey"`
	AttributeValue string `json:"attributeValue"`
}

func NewExternalAssetOwnerLoanAttributesData(
	loanID int64,
	loanExternalID string,
	hasLoanLevelCopy bool,
	copiedFromTransferID *int64,
	attributes []ExternalAssetOwnerLoanAttributeData,
) *ExternalAssetOwnerLoanAttributesData {
	return &ExternalAssetOwnerLoanAttributesData{
		LoanID:               loanID,
		LoanExternalID:       loanExternalID,
		HasLoanLevelCopy:     hasLoanLevelCopy,
		CopiedFromTransferID: copiedFromTransferID,
		Attributes:           attributes,
	}
}

func NewExternalAssetOwnerLoanAttributeData(attributeKey, attributeValue string) ExternalAssetOwnerLoanAttributeData {
	return ExternalAssetOwnerLoanAttributeData{
		AttributeKey:   attributeKey,
		AttributeValue: attributeValue,
	}
}
