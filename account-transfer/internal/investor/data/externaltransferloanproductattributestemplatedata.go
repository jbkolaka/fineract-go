package data

// ExternalTransferLoanProductAttributesTemplateData represents a template entry
// for an external transfer loan product attribute.
type ExternalTransferLoanProductAttributesTemplateData struct {
	AttributeID     int64    `json:"attributeId"`
	LoanProductID   int64    `json:"loanProductId"`
	AttributeKey    string   `json:"attributeKey"`
	AttributeValues []string `json:"attributeValues"`
	IsMultiValue    bool     `json:"isMultiValue"`
}
