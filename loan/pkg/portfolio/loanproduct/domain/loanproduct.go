package domain

import "time"

// LoanProduct mirrors org.apache.fineract.portfolio.loanproduct.domain.LoanProduct
// and its embedded term, min/max, tranche and guarantee details for the supported slice.
type LoanProduct struct {
	ID          int64
	Name        string
	ShortName   string
	Description *string
	ExternalID  *string
	FundID      *int64

	IncludeInBorrowerCycle bool
	UseBorrowerCycle       bool
	StartDate              *time.Time
	CloseDate              *time.Time

	CurrencyCode       string
	DigitsAfterDecimal int
	InMultiplesOf      *int

	Principal                 float64
	MinPrincipal              *float64
	MaxPrincipal              *float64
	NumberOfRepayments        int
	MinNumberRepayments       *int
	MaxNumberRepayments       *int
	RepaymentEvery            int
	RepaymentFrequencyType    int
	FirstRepaymentDayOfMonth  *int
	SecondRepaymentDayOfMonth *int
	FixedLength               *int

	InterestRatePerPeriod     float64
	MinInterestRatePerPeriod  *float64
	MaxInterestRatePerPeriod  *float64
	InterestRateFrequencyType int
	AnnualInterestRate        float64

	AmortizationType                      int
	InterestType                          int
	InterestCalculationPeriodType         int
	AllowPartialPeriodInterestCalculation bool
	InArrearsTolerance                    *float64

	TransactionProcessingStrategyCode string
	TransactionProcessingStrategyName string

	GraceOnPrincipalPayment               int
	RecurringMoratoriumOnPrincipalPeriods int
	GraceOnInterestPayment                int
	GraceOnInterestCharged                int
	GraceOnArrearsAgeing                  int
	OverdueDaysForNPA                     *int

	DaysInMonthType                              int
	DaysInYearType                               int
	IsInterestRecalculationEnabled               bool
	MinimumDaysBetweenDisbursalAndFirstRepayment *int
	CanDefineInstallmentAmount                   bool
	InstallmentAmountInMultiplesOf               *int
	RepaymentStartDateType                       int
	AccountingRule                               int

	CanUseForTopup                         bool
	FixedPrincipalPercentagePerInstallment *float64
	PrincipalThresholdForLastInstallment   float64

	MultiDisburseLoan                        bool
	MaxTrancheCount                          *int
	OutstandingLoanBalance                   *float64
	AllowFullTermForTranche                  bool
	DisallowExpectedDisbursements            bool
	AllowApprovedDisbursedAmountsOverApplied bool
	OverAppliedCalculationType               *string
	OverAppliedNumber                        *int

	HoldGuaranteeFunds            bool
	MandatoryGuarantee            *float64
	MinimumGuaranteeFromOwnFunds  *float64
	MinimumGuaranteeFromGuarantor *float64

	AccountMovesOutOfNPAOnlyOnArrearsCompletion bool
	AllowVariableInstallments                   bool
	MinimumGap                                  *int
	MaximumGap                                  *int

	EnableDownPayment                       bool
	DisbursedAmountPercentageForDownPayment *float64
	EnableAutoRepaymentForDownPayment       bool
	EnableAccrualActivityPosting            bool
	IsEqualAmortization                     bool

	DueDaysForRepaymentEvent          *int
	OverDueDaysForRepaymentEvent      *int
	EnableInstallmentLevelDelinquency bool

	AllowAttributeOverrides AttributeOverrides

	CreatedOnUtc      time.Time
	LastModifiedOnUtc time.Time
}

// AttributeOverrides mirrors LoanProductConfigurableAttributes, stored as JSONB.
type AttributeOverrides struct {
	AmortizationType                   bool `json:"amortizationType"`
	InterestType                       bool `json:"interestType"`
	TransactionProcessingStrategyCode  bool `json:"transactionProcessingStrategyCode"`
	InterestCalculationPeriodType      bool `json:"interestCalculationPeriodType"`
	InArrearsTolerance                 bool `json:"inArrearsTolerance"`
	RepaymentEvery                     bool `json:"repaymentEvery"`
	GraceOnPrincipalAndInterestPayment bool `json:"graceOnPrincipalAndInterestPayment"`
	GraceOnArrearsAgeing               bool `json:"graceOnArrearsAgeing"`
}

// ProductGuaranteeData mirrors the guarantee values bundled in productGuaranteeData.
type ProductGuaranteeData struct {
	ID                            int64    `json:"id,omitempty"`
	ProductID                     int64    `json:"productId,omitempty"`
	MandatoryGuarantee            *float64 `json:"mandatoryGuarantee,omitempty"`
	MinimumGuaranteeFromOwnFunds  *float64 `json:"minimumGuaranteeFromOwnFunds,omitempty"`
	MinimumGuaranteeFromGuarantor *float64 `json:"minimumGuaranteeFromGuarantor,omitempty"`
}

// LoanProductDateException mirrors LoanProductDateException.
type LoanProductDateException struct {
	StartDate string
	CloseDate string
}
