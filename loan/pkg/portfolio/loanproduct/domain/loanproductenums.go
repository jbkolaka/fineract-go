package domain

import "github.com/jbkolaka/fineract-go/fineract-common/core"

// Enum values mirror PeriodFrequencyType, AmortizationMethod, InterestMethod,
// InterestCalculationPeriodMethod, RepaymentStartDateType, DaysInMonthType,
// DaysInYearType and AccountingRuleType.

const (
	FrequencyDays        = 0
	FrequencyWeeks       = 1
	FrequencyMonths      = 2
	FrequencyYears       = 3
	FrequencyWholeTerm   = 4
	FrequencyInvalid     = 5
	FrequencySemiMonthly = 6

	AmortizationEqualPrincipal    = 0
	AmortizationEqualInstallments = 1

	InterestDecliningBalance = 0
	InterestFlat             = 1

	InterestPeriodDaily                 = 0
	InterestPeriodSameAsRepaymentPeriod = 1

	RepaymentStartInvalid          = 0
	RepaymentStartDisbursementDate = 1
	RepaymentStartSubmittedOnDate  = 2

	DaysInMonthActual = 1
	DaysInMonth30     = 30

	DaysInYearActual = 1
	DaysInYear360    = 360
	DaysInYear364    = 364
	DaysInYear365    = 365

	AccountingNone            = 1
	AccountingCashBased       = 2
	AccountingAccrualPeriodic = 3
	AccountingAccrualUpfront  = 4
)

func RepaymentFrequencyOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 0, Code: "repaymentFrequency.periodFrequencyType.days", Value: "Days"},
		{ID: 1, Code: "repaymentFrequency.periodFrequencyType.weeks", Value: "Weeks"},
		{ID: 2, Code: "repaymentFrequency.periodFrequencyType.months", Value: "Months"},
		{ID: 3, Code: "repaymentFrequency.periodFrequencyType.years", Value: "Years"},
		{ID: 6, Code: "repaymentFrequency.periodFrequencyType.semiMonthly", Value: "Semi Monthly"},
	}
}

func InterestRateFrequencyOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 2, Code: "interestRateFrequency.periodFrequencyType.months", Value: "Per month"},
		{ID: 3, Code: "interestRateFrequency.periodFrequencyType.years", Value: "Per year"},
		{ID: 4, Code: "interestRateFrequency.periodFrequencyType.whole_term", Value: "Whole term"},
	}
}

func AmortizationOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 0, Code: "amortizationType.equal.principal", Value: "Equal principal payments"},
		{ID: 1, Code: "amortizationType.equal.installments", Value: "Equal installments"},
	}
}

func InterestTypeOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 0, Code: "interestType.declining.balance", Value: "Declining Balance"},
		{ID: 1, Code: "interestType.flat", Value: "Flat"},
	}
}

func InterestCalculationPeriodOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 0, Code: "interestCalculationPeriodType.daily", Value: "Daily"},
		{ID: 1, Code: "interestCalculationPeriodType.same.as.repayment.period", Value: "Same as repayment period"},
	}
}

func AccountingRuleOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 1, Code: "accountingRuleType.none", Value: "No accounting"},
		{ID: 2, Code: "accountingRuleType.cash", Value: "Cash based accounting"},
		{ID: 3, Code: "accountingRuleType.accrual.periodic", Value: "Periodic accrual accounting"},
		{ID: 4, Code: "accountingRuleType.accrual.upfront", Value: "Upfront accrual accounting"},
	}
}

func DaysInMonthOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 1, Code: "DaysInMonthType.actual", Value: "Actual"},
		{ID: 30, Code: "DaysInMonthType.days360", Value: "30 days"},
	}
}

func DaysInYearOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 1, Code: "DaysInYearType.actual", Value: "Actual"},
		{ID: 360, Code: "DaysInYearType.days360", Value: "360 days"},
		{ID: 364, Code: "DaysInYearType.days364", Value: "364 days"},
		{ID: 365, Code: "DaysInYearType.days365", Value: "365 days"},
	}
}

func RepaymentStartDateOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 1, Code: "repaymentStartDateType.disbursementDate", Value: "Disbursement Date"},
		{ID: 2, Code: "repaymentStartDateType.submittedOnDate", Value: "Submitted On Date"},
	}
}

func ValueConditionOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		{ID: 2, Code: "loanProductValueConditionType.equal", Value: "Equal"},
		{ID: 3, Code: "loanProductValueConditionType.greaterthan", Value: "Greater than"},
	}
}

func RepaymentFrequencyType(id int) core.EnumOptionData {
	for _, o := range RepaymentFrequencyOptions() {
		if int(o.ID) == id {
			return o
		}
	}
	return core.EnumOptionData{ID: 5, Code: "periodFrequencyType.invalid", Value: "Invalid"}
}

func InterestRateFrequencyType(id int) core.EnumOptionData {
	for _, o := range InterestRateFrequencyOptions() {
		if int(o.ID) == id {
			return o
		}
	}
	return core.EnumOptionData{ID: 5, Code: "periodFrequencyType.invalid", Value: "Invalid"}
}

func AmortizationType(id int) core.EnumOptionData {
	for _, o := range AmortizationOptions() {
		if int(o.ID) == id {
			return o
		}
	}
	return core.EnumOptionData{ID: -1, Code: "amortizationType.invalid", Value: "Invalid"}
}

func InterestType(id int) core.EnumOptionData {
	for _, o := range InterestTypeOptions() {
		if int(o.ID) == id {
			return o
		}
	}
	return core.EnumOptionData{ID: -1, Code: "interestType.invalid", Value: "Invalid"}
}

func InterestCalculationPeriodType(id int) core.EnumOptionData {
	for _, o := range InterestCalculationPeriodOptions() {
		if int(o.ID) == id {
			return o
		}
	}
	return core.EnumOptionData{ID: -1, Code: "interestCalculationPeriodType.invalid", Value: "Invalid"}
}

func AccountingRuleType(id int) core.EnumOptionData {
	for _, o := range AccountingRuleOptions() {
		if int(o.ID) == id {
			return o
		}
	}
	return core.EnumOptionData{ID: 0, Code: "accountingRuleType.invalid", Value: "Invalid"}
}

func DaysInMonthType(id int) core.EnumOptionData {
	for _, o := range DaysInMonthOptions() {
		if int(o.ID) == id {
			return o
		}
	}
	return core.EnumOptionData{ID: 0, Code: "DaysInMonthType.invalid", Value: "Invalid"}
}

func DaysInYearType(id int) core.EnumOptionData {
	for _, o := range DaysInYearOptions() {
		if int(o.ID) == id {
			return o
		}
	}
	return core.EnumOptionData{ID: 0, Code: "DaysInYearType.invalid", Value: "Invalid"}
}

func RepaymentStartDateType(id int) core.EnumOptionData {
	for _, o := range RepaymentStartDateOptions() {
		if int(o.ID) == id {
			return o
		}
	}
	return core.EnumOptionData{ID: 0, Code: "repaymentStartDateType.invalid", Value: "Invalid"}
}

// StrategyOption mirrors TransactionProcessingStrategyData. The entries follow
// LoanRepaymentScheduleTransactionProcessorFactory and its registered strategies.
type StrategyOption struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

var TransactionProcessingStrategies = []StrategyOption{
	{ID: 1, Code: "mifos-standard-strategy", Name: "Penalties, Fees, Interest, Principal order"},
	{ID: 2, Code: "heavensfamily-strategy", Name: "HeavensFamily Unique"},
	{ID: 3, Code: "creocore-strategy", Name: "Creocore Unique"},
	{ID: 4, Code: "rbi-india-strategy", Name: "Overdue/Due Fee/Int,Principal"},
	{ID: 5, Code: "interest-principal-penalties-fees-order-strategy", Name: "Interest, Principal, Penalties, Fees Order"},
	{ID: 6, Code: "principal-interest-penalties-fees-order-strategy", Name: "Principal, Interest, Penalties, Fees Order"},
	{ID: 7, Code: "early-repayment-strategy", Name: "Early Repayment Strategy"},
	{ID: 8, Code: "due-penalty-fee-interest-principal-in-advance-principal-penalty-fee-interest-strategy", Name: "Due penalty, fee, interest, principal, In advance principal, penalty, fee, interest"},
	{ID: 9, Code: "due-penalty-interest-principal-fee-in-advance-penalty-interest-principal-fee-strategy", Name: "Due penalty, interest, principal, fee, In advance penalty, interest, principal, fee"},
	{ID: 10, Code: "advanced-payment-allocation-strategy", Name: "Advanced Payment Allocation Strategy"},
}

func FindStrategy(code string) (StrategyOption, bool) {
	for _, s := range TransactionProcessingStrategies {
		if s.Code == code {
			return s, true
		}
	}
	return StrategyOption{}, false
}

// AnnualInterestRate mirrors the APR conversion used by LoanProductRelatedDetail.
func AnnualInterestRate(rate float64, frequency int) float64 {
	switch frequency {
	case FrequencyMonths:
		return rate * 12
	case FrequencyYears:
		return rate
	default:
		return 0
	}
}
