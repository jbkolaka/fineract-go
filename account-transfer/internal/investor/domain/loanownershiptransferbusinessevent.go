package domain

// LoanOwnershipTransferBusinessEvent is raised when ownership of a loan is
// transferred.
type LoanOwnershipTransferBusinessEvent struct {
	InvestorBusinessEvent
}

const loanOwnershipTransferBusinessEventType = "LoanOwnershipTransferBusinessEvent"

func NewLoanOwnershipTransferBusinessEvent(value *ExternalAssetOwnerTransfer, loan *loandomain.Loan) *LoanOwnershipTransferBusinessEvent {
	return &LoanOwnershipTransferBusinessEvent{
		InvestorBusinessEvent: *NewInvestorBusinessEvent(value, loan),
	}
}

func (e *LoanOwnershipTransferBusinessEvent) Type() string {
	return loanOwnershipTransferBusinessEventType
}
