package data

// ExternalTransferLoanData holds a loan reference used by an external asset
// owner transfer.
type ExternalTransferLoanData struct {
	LoanID     int64  `json:"loanId"`
	ExternalID string `json:"externalId"`
}
