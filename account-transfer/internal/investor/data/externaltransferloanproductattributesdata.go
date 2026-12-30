package data

// ExternalTransferLoanProductAttributesData represents an external transfer loan
// product attribute.
type ExternalTransferLoanProductAttributesData struct {
	AttributeID    int64  `json:"attributeId"`
	LoanProductID  int64  `json:"loanProductId"`
	AttributeKey   string `json:"attributeKey"`
	AttributeValue string `json:"attributeValue"`
}
