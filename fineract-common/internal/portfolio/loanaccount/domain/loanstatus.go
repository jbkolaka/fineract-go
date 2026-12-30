package domain

// LoanStatus represents the lifecycle status of a loan. It is the local
// configuration-domain view of the loan status enum.
type LoanStatus int

const (
	LoanStatusInvalid LoanStatus = iota
	LoanStatusSubmittedAndPendingApproval
	LoanStatusApproved
	LoanStatusActive
	LoanStatusWithdrawnByApplicant
	LoanStatusRejected
	LoanStatusClosedObligationsMet
	LoanStatusClosedWrittenOff
	LoanStatusClosedRescheduled
	LoanStatusOverpaid
)

var allLoanStatuses = []LoanStatus{
	LoanStatusInvalid,
	LoanStatusSubmittedAndPendingApproval,
	LoanStatusApproved,
	LoanStatusActive,
	LoanStatusWithdrawnByApplicant,
	LoanStatusRejected,
	LoanStatusClosedObligationsMet,
	LoanStatusClosedWrittenOff,
	LoanStatusClosedRescheduled,
	LoanStatusOverpaid,
}

// AllLoanStatuses lists every loan status.
func AllLoanStatuses() []LoanStatus {
	out := make([]LoanStatus, len(allLoanStatuses))
	copy(out, allLoanStatuses)
	return out
}

// Name returns the canonical configuration value spelling of the status.
func (s LoanStatus) Name() string {
	switch s {
	case LoanStatusSubmittedAndPendingApproval:
		return "Submitted and pending approval"
	case LoanStatusApproved:
		return "Approved"
	case LoanStatusActive:
		return "Active"
	case LoanStatusWithdrawnByApplicant:
		return "Withdrawn by applicant"
	case LoanStatusRejected:
		return "Rejected"
	case LoanStatusClosedObligationsMet:
		return "Closed (obligations met)"
	case LoanStatusClosedWrittenOff:
		return "Closed (written off)"
	case LoanStatusClosedRescheduled:
		return "Closed (rescheduled)"
	case LoanStatusOverpaid:
		return "Overpaid"
	default:
		return "Invalid"
	}
}
