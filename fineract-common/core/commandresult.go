package core

// CommandProcessingResult mirrors org.apache.fineract.infrastructure.core.data.CommandProcessingResult.
// Fineract serializes responses with JsonInclude.Include.NON_NULL, so empty fields are omitted.
type CommandProcessingResult struct {
	CommandID           *int64         `json:"commandId,omitempty"`
	OfficeID            *int64         `json:"officeId,omitempty"`
	GroupID             *int64         `json:"groupId,omitempty"`
	ClientID            *int64         `json:"clientId,omitempty"`
	LoanID              *int64         `json:"loanId,omitempty"`
	SavingsID           *int64         `json:"savingsId,omitempty"`
	ResourceID          *int64         `json:"resourceId,omitempty"`
	SubResourceID       *int64         `json:"subResourceId,omitempty"`
	TransactionID       string         `json:"transactionId,omitempty"`
	Changes             map[string]any `json:"changes,omitempty"`
	CreditBureauReport  map[string]any `json:"creditBureauReportData,omitempty"`
	ResourceIdentifier  string         `json:"resourceIdentifier,omitempty"`
	ProductID           *int64         `json:"productId,omitempty"`
	RollbackTransaction *bool          `json:"rollbackTransaction,omitempty"`
	ResourceExternalID  string         `json:"resourceExternalId,omitempty"`
	SubResourceExtID    string         `json:"subResourceExternalId,omitempty"`
	LoanExternalID      string         `json:"loanExternalId,omitempty"`
}

func Int64Ptr(v int64) *int64 { return &v }
