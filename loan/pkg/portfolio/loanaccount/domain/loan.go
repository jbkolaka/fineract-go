package domain

import "time"

// Loan mirrors the core fields of org.apache.fineract.portfolio.loanaccount.domain.Loan.
type Loan struct {
	ID                                    int64
	AccountNo                             string
	ExternalID                            *string
	ClientID                              *int64
	GroupID                               *int64
	OfficeID                              int64
	ProductID                             int64
	LoanType                              int
	Status                                int
	CurrencyCode                          string
	DigitsAfterDecimal                    int
	InMultiplesOf                         *int
	Principal                             float64
	ApprovedPrincipal                     float64
	NetDisbursalAmount                    *float64
	LoanTermFrequency                     int
	LoanTermFrequencyType                 int
	NumberOfRepayments                    int
	RepaymentEvery                        int
	RepaymentFrequencyType                int
	FirstRepaymentDayOfMonth              *int
	SecondRepaymentDayOfMonth             *int
	FixedLength                           *int
	InterestRatePerPeriod                 float64
	InterestRateFrequencyType             int
	AnnualInterestRate                    float64
	AmortizationType                      int
	InterestType                          int
	InterestCalculationPeriodType         int
	AllowPartialPeriodInterestCalculation bool
	InArrearsTolerance                    *float64
	TransactionProcessingStrategyCode     string
	TransactionProcessingStrategyName     string
	GraceOnPrincipalPayment               int
	RecurringMoratoriumOnPrincipalPeriods int
	GraceOnInterestPayment                int
	GraceOnInterestCharged                int
	GraceOnArrearsAgeing                  int
	DaysInMonthType                       int
	DaysInYearType                        int
	ExpectedDisbursementDate              time.Time
	DisbursementDate                      *time.Time
	SubmittedOnDate                       time.Time
	ApprovedOnDate                        *time.Time
	RejectedOnDate                        *time.Time
	WithdrawnOnDate                       *time.Time
	ClosedOnDate                          *time.Time
	SubmittedByUserID                     *int64
	ApprovedBy                            *int64
	RejectedBy                            *int64
	WithdrawnBy                           *int64
	DisbursedBy                           *int64
	ClosedBy                              *int64
	LoanOfficerID                         *int64
	LoanPurposeID                         *int64
	FundID                                *int64
	TotalOverpaid                         float64
	CreatedOnUtc                          time.Time
	LastModifiedOnUtc                     time.Time
}

// RepaymentScheduleInstallment mirrors LoanRepaymentScheduleInstallment.
type RepaymentScheduleInstallment struct {
	ID                   int64
	LoanID               int64
	Installment          int
	FromDate             time.Time
	DueDate              time.Time
	ObligationsMetOnDate *time.Time
	DaysInPeriod         int
	PrincipalAmount      float64
	PrincipalPaid        float64
	InterestAmount       float64
	InterestPaid         float64
	FeeChargesAmount     float64
	PenaltyChargesAmount float64
}

func (i RepaymentScheduleInstallment) PrincipalOutstanding() float64 {
	return round2(i.PrincipalAmount - i.PrincipalPaid)
}

func (i RepaymentScheduleInstallment) InterestOutstanding() float64 {
	return round2(i.InterestAmount - i.InterestPaid)
}

func (i RepaymentScheduleInstallment) TotalDue() float64 {
	return round2(i.PrincipalAmount + i.InterestAmount + i.FeeChargesAmount + i.PenaltyChargesAmount)
}

func (i RepaymentScheduleInstallment) TotalOutstanding() float64 {
	return round2(i.PrincipalOutstanding() + i.InterestOutstanding() + i.FeeChargesAmount + i.PenaltyChargesAmount)
}

func (i RepaymentScheduleInstallment) Complete() bool {
	return i.TotalOutstanding() <= 0.000001
}

// LoanTransaction mirrors the core fields of LoanTransaction.
type LoanTransaction struct {
	ID                     int64
	LoanID                 int64
	OfficeID               int64
	ExternalID             *string
	Type                   int
	Date                   time.Time
	SubmittedOnDate        time.Time
	CurrencyCode           string
	Amount                 float64
	PrincipalPortion       float64
	InterestPortion        float64
	FeeChargesPortion      float64
	PenaltyChargesPortion  float64
	OverpaymentPortion     float64
	OutstandingLoanBalance float64
	NetDisbursalAmount     *float64
	PaymentTypeID          *int64
	AccountNumber          *string
	CheckNumber            *string
	ReceiptNumber          *string
	BankNumber             *string
	RoutingCode            *string
	Note                   *string
	ManuallyReversed       bool
	CreatedOnUtc           time.Time
}

// DisbursementSummary provides the current totals for repayment processing.
type RepaymentAllocation struct {
	Principal   float64
	Interest    float64
	Overpayment float64
}

// NumericRound2 rounds a monetary value to two decimal places.
func NumericRound2(v float64) float64 {
	return round2(v)
}

func round2(v float64) float64 {
	return float64(int64(v*100+sign(v)*0.5)) / 100
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}
