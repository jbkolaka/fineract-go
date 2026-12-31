package domain

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

const (
	LoanStatusInvalid              = 0
	LoanStatusSubmittedAndPending  = 100
	LoanStatusApproved             = 200
	LoanStatusActive               = 300
	LoanStatusWithdrawnByClient    = 400
	LoanStatusRejected             = 500
	LoanStatusClosedObligationsMet = 600
	LoanStatusClosedWrittenOff     = 601
	LoanStatusClosedRescheduled    = 602
	LoanStatusOverpaid             = 700

	LoanTypeIndividual = 1
	LoanTypeGroup      = 2
	LoanTypeJLG        = 3
	LoanTypeGLIM       = 4
	LoanTypeGSIM       = 5

	TransactionTypeDisbursement = 1
	TransactionTypeRepayment    = 2

	PeriodDays        = 0
	PeriodWeeks       = 1
	PeriodMonths      = 2
	PeriodYears       = 3
	PeriodWholeTerm   = 4
	PeriodSemiMonthly = 6

	AmortizationEqualPrincipal    = 0
	AmortizationEqualInstallments = 1

	InterestDecliningBalance = 0
	InterestFlat             = 1

	InterestPeriodDaily                 = 0
	InterestPeriodSameAsRepaymentPeriod = 1
)

// LoanStatusData mirrors LoanStatusEnumData.
type LoanStatusData struct {
	ID                   int64  `json:"id"`
	Code                 string `json:"code"`
	Value                string `json:"value"`
	PendingApproval      bool   `json:"pendingApproval"`
	WaitingForDisbursal  bool   `json:"waitingForDisbursal"`
	Active               bool   `json:"active"`
	ClosedObligationsMet bool   `json:"closedObligationsMet"`
	ClosedWrittenOff     bool   `json:"closedWrittenOff"`
	ClosedRescheduled    bool   `json:"closedRescheduled"`
	Closed               bool   `json:"closed"`
	Overpaid             bool   `json:"overpaid"`
}

func Status(status int) LoanStatusData {
	var code, value string
	switch status {
	case LoanStatusSubmittedAndPending:
		code, value = "loanStatusType.submitted.and.pending.approval", "Submitted and pending approval"
	case LoanStatusApproved:
		code, value = "loanStatusType.approved", "Approved"
	case LoanStatusActive:
		code, value = "loanStatusType.active", "Active"
	case LoanStatusWithdrawnByClient:
		code, value = "loanStatusType.withdrawn.by.client", "Withdrawn by applicant"
	case LoanStatusRejected:
		code, value = "loanStatusType.rejected", "Rejected"
	case LoanStatusClosedObligationsMet:
		code, value = "loanStatusType.closed.obligations.met", "Closed (obligations met)"
	case LoanStatusClosedWrittenOff:
		code, value = "loanStatusType.closed.written.off", "Closed (written off)"
	case LoanStatusClosedRescheduled:
		code, value = "loanStatusType.closed.reschedule.outstanding.amount", "Closed (rescheduled)"
	case LoanStatusOverpaid:
		code, value = "loanStatusType.overpaid", "Overpaid"
	default:
		code, value = "loanStatusType.invalid", "Invalid"
	}
	return LoanStatusData{
		ID: int64(status), Code: code, Value: value,
		PendingApproval:      status == LoanStatusSubmittedAndPending,
		WaitingForDisbursal:  status == LoanStatusApproved,
		Active:               status == LoanStatusActive,
		ClosedObligationsMet: status == LoanStatusClosedObligationsMet,
		ClosedWrittenOff:     status == LoanStatusClosedWrittenOff,
		ClosedRescheduled:    status == LoanStatusClosedRescheduled,
		Closed:               status == LoanStatusClosedObligationsMet || status == LoanStatusClosedWrittenOff || status == LoanStatusClosedRescheduled,
		Overpaid:             status == LoanStatusOverpaid,
	}
}

func LoanType(loanType int) core.EnumOptionData {
	switch loanType {
	case LoanTypeIndividual:
		return core.EnumOptionData{ID: 1, Code: "accountType.individual", Value: "Individual"}
	case LoanTypeGroup:
		return core.EnumOptionData{ID: 2, Code: "accountType.group", Value: "Group"}
	case LoanTypeJLG:
		return core.EnumOptionData{ID: 3, Code: "accountType.jlg", Value: "JLG"}
	case LoanTypeGLIM:
		return core.EnumOptionData{ID: 4, Code: "accountType.glim", Value: "GLIM"}
	case LoanTypeGSIM:
		return core.EnumOptionData{ID: 5, Code: "accountType.gsim", Value: "GSIM"}
	default:
		return core.EnumOptionData{ID: 0, Code: "accountType.invalid", Value: "Invalid"}
	}
}

func TransactionType(t int) core.EnumOptionData {
	switch t {
	case TransactionTypeDisbursement:
		return core.EnumOptionData{ID: 1, Code: "loanTransactionType.disbursement", Value: "Disbursement"}
	case TransactionTypeRepayment:
		return core.EnumOptionData{ID: 2, Code: "loanTransactionType.repayment", Value: "Repayment"}
	default:
		return core.EnumOptionData{ID: int64(t), Code: "loanTransactionType.invalid", Value: "Invalid"}
	}
}

func PeriodFrequencyType(id int) core.EnumOptionData {
	switch id {
	case PeriodDays:
		return core.EnumOptionData{ID: 0, Code: "repaymentFrequency.periodFrequencyType.days", Value: "Days"}
	case PeriodWeeks:
		return core.EnumOptionData{ID: 1, Code: "repaymentFrequency.periodFrequencyType.weeks", Value: "Weeks"}
	case PeriodMonths:
		return core.EnumOptionData{ID: 2, Code: "repaymentFrequency.periodFrequencyType.months", Value: "Months"}
	case PeriodYears:
		return core.EnumOptionData{ID: 3, Code: "repaymentFrequency.periodFrequencyType.years", Value: "Years"}
	case PeriodSemiMonthly:
		return core.EnumOptionData{ID: 6, Code: "repaymentFrequency.periodFrequencyType.semiMonthly", Value: "Semi Monthly"}
	default:
		return core.EnumOptionData{ID: 5, Code: "periodFrequencyType.invalid", Value: "Invalid"}
	}
}

func InterestRateFrequencyType(id int) core.EnumOptionData {
	switch id {
	case PeriodMonths:
		return core.EnumOptionData{ID: 2, Code: "interestRateFrequency.periodFrequencyType.months", Value: "Per month"}
	case PeriodYears:
		return core.EnumOptionData{ID: 3, Code: "interestRateFrequency.periodFrequencyType.years", Value: "Per year"}
	case PeriodWholeTerm:
		return core.EnumOptionData{ID: 4, Code: "interestRateFrequency.periodFrequencyType.whole_term", Value: "Whole term"}
	default:
		return core.EnumOptionData{ID: 5, Code: "periodFrequencyType.invalid", Value: "Invalid"}
	}
}

func AmortizationType(id int) core.EnumOptionData {
	if id == AmortizationEqualPrincipal {
		return core.EnumOptionData{ID: 0, Code: "amortizationType.equal.principal", Value: "Equal principal payments"}
	}
	if id == AmortizationEqualInstallments {
		return core.EnumOptionData{ID: 1, Code: "amortizationType.equal.installments", Value: "Equal installments"}
	}
	return core.EnumOptionData{ID: int64(id), Code: "amortizationType.invalid", Value: "Invalid"}
}

func InterestType(id int) core.EnumOptionData {
	if id == InterestDecliningBalance {
		return core.EnumOptionData{ID: 0, Code: "interestType.declining.balance", Value: "Declining Balance"}
	}
	if id == InterestFlat {
		return core.EnumOptionData{ID: 1, Code: "interestType.flat", Value: "Flat"}
	}
	return core.EnumOptionData{ID: int64(id), Code: "interestType.invalid", Value: "Invalid"}
}

func InterestCalculationPeriodType(id int) core.EnumOptionData {
	if id == InterestPeriodDaily {
		return core.EnumOptionData{ID: 0, Code: "interestCalculationPeriodType.daily", Value: "Daily"}
	}
	if id == InterestPeriodSameAsRepaymentPeriod {
		return core.EnumOptionData{ID: 1, Code: "interestCalculationPeriodType.same.as.repayment.period", Value: "Same as repayment period"}
	}
	return core.EnumOptionData{ID: int64(id), Code: "interestCalculationPeriodType.invalid", Value: "Invalid"}
}

func DateString(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}
