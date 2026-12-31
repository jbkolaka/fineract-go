package data

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/loan/pkg/portfolio/loanaccount/domain"
)

type CurrencyData struct {
	Code          string `json:"code"`
	Name          string `json:"name,omitempty"`
	DecimalPlaces int    `json:"decimalPlaces"`
	InMultiplesOf *int   `json:"inMultiplesOf,omitempty"`
	DisplaySymbol string `json:"displaySymbol,omitempty"`
	NameCode      string `json:"nameCode,omitempty"`
}

type LoanData struct {
	ID              int64                 `json:"id"`
	AccountNo       string                `json:"accountNo"`
	ExternalID      *string               `json:"externalId,omitempty"`
	Status          domain.LoanStatusData `json:"status"`
	ClientID        *int64                `json:"clientId,omitempty"`
	GroupID         *int64                `json:"groupId,omitempty"`
	OfficeID        int64                 `json:"officeId"`
	LoanProductID   int64                 `json:"loanProductId"`
	LoanProductName string                `json:"loanProductName,omitempty"`
	LoanType        core.EnumOptionData   `json:"loanType"`

	Currency                              CurrencyData        `json:"currency"`
	Principal                             float64             `json:"principal"`
	ApprovedPrincipal                     float64             `json:"approvedPrincipal"`
	ProposedPrincipal                     float64             `json:"proposedPrincipal"`
	NetDisbursalAmount                    *float64            `json:"netDisbursalAmount,omitempty"`
	TermFrequency                         int                 `json:"termFrequency"`
	TermPeriodFrequencyType               core.EnumOptionData `json:"termPeriodFrequencyType"`
	NumberOfRepayments                    int                 `json:"numberOfRepayments"`
	RepaymentEvery                        int                 `json:"repaymentEvery"`
	FirstRepaymentDayOfMonth              *int                `json:"firstRepaymentDayOfMonth,omitempty"`
	SecondRepaymentDayOfMonth             *int                `json:"secondRepaymentDayOfMonth,omitempty"`
	FixedLength                           *int                `json:"fixedLength,omitempty"`
	RepaymentFrequencyType                core.EnumOptionData `json:"repaymentFrequencyType"`
	InterestRatePerPeriod                 float64             `json:"interestRatePerPeriod"`
	InterestRateFrequencyType             core.EnumOptionData `json:"interestRateFrequencyType"`
	AnnualInterestRate                    float64             `json:"annualInterestRate"`
	AmortizationType                      core.EnumOptionData `json:"amortizationType"`
	InterestType                          core.EnumOptionData `json:"interestType"`
	InterestCalculationPeriodType         core.EnumOptionData `json:"interestCalculationPeriodType"`
	AllowPartialPeriodInterestCalculation bool                `json:"allowPartialPeriodInterestCalculation"`
	InArrearsTolerance                    *float64            `json:"inArrearsTolerance,omitempty"`
	TransactionProcessingStrategyCode     string              `json:"transactionProcessingStrategyCode"`
	TransactionProcessingStrategyName     string              `json:"transactionProcessingStrategyName,omitempty"`
	GraceOnPrincipalPayment               int                 `json:"graceOnPrincipalPayment"`
	RecurringMoratoriumOnPrincipalPeriods int                 `json:"recurringMoratoriumOnPrincipalPeriods"`
	GraceOnInterestPayment                int                 `json:"graceOnInterestPayment"`
	GraceOnInterestCharged                int                 `json:"graceOnInterestCharged"`
	GraceOnArrearsAgeing                  int                 `json:"graceOnArrearsAgeing"`

	Timeline *LoanTimelineData `json:"timeline,omitempty"`
	Summary  *LoanSummaryData  `json:"summary,omitempty"`

	RepaymentSchedule *LoanScheduleData     `json:"repaymentSchedule,omitempty"`
	Transactions      []LoanTransactionData `json:"transactions,omitempty"`
}

type LoanTimelineData struct {
	SubmittedOnDate          *string `json:"submittedOnDate,omitempty"`
	RejectedOnDate           *string `json:"rejectedOnDate,omitempty"`
	WithdrawnOnDate          *string `json:"withdrawnOnDate,omitempty"`
	ApprovedOnDate           *string `json:"approvedOnDate,omitempty"`
	ExpectedDisbursementDate *string `json:"expectedDisbursementDate,omitempty"`
	ActualDisbursementDate   *string `json:"actualDisbursementDate,omitempty"`
	ClosedOnDate             *string `json:"closedOnDate,omitempty"`
}

type LoanSummaryData struct {
	Currency                  CurrencyData `json:"currency"`
	PrincipalDisbursed        float64      `json:"principalDisbursed"`
	PrincipalPaid             float64      `json:"principalPaid"`
	PrincipalOutstanding      float64      `json:"principalOutstanding"`
	PrincipalOverdue          float64      `json:"principalOverdue"`
	InterestCharged           float64      `json:"interestCharged"`
	InterestPaid              float64      `json:"interestPaid"`
	InterestOutstanding       float64      `json:"interestOutstanding"`
	InterestOverdue           float64      `json:"interestOverdue"`
	FeeChargesCharged         float64      `json:"feeChargesCharged"`
	FeeChargesPaid            float64      `json:"feeChargesPaid"`
	FeeChargesOutstanding     float64      `json:"feeChargesOutstanding"`
	FeeChargesOverdue         float64      `json:"feeChargesOverdue"`
	PenaltyChargesCharged     float64      `json:"penaltyChargesCharged"`
	PenaltyChargesPaid        float64      `json:"penaltyChargesPaid"`
	PenaltyChargesOutstanding float64      `json:"penaltyChargesOutstanding"`
	PenaltyChargesOverdue     float64      `json:"penaltyChargesOverdue"`
	TotalExpectedRepayment    float64      `json:"totalExpectedRepayment"`
	TotalRepayment            float64      `json:"totalRepayment"`
	TotalExpectedCostOfLoan   float64      `json:"totalExpectedCostOfLoan"`
	TotalCostOfLoan           float64      `json:"totalCostOfLoan"`
	TotalWaived               float64      `json:"totalWaived"`
	TotalWrittenOff           float64      `json:"totalWrittenOff"`
	TotalOutstanding          float64      `json:"totalOutstanding"`
	TotalOverdue              float64      `json:"totalOverdue"`
}

type LoanScheduleData struct {
	Currency                   CurrencyData             `json:"currency"`
	LoanTermInDays             int                      `json:"loanTermInDays"`
	TotalPrincipalDisbursed    float64                  `json:"totalPrincipalDisbursed"`
	TotalPrincipalExpected     float64                  `json:"totalPrincipalExpected"`
	TotalPrincipalPaid         float64                  `json:"totalPrincipalPaid"`
	TotalInterestCharged       float64                  `json:"totalInterestCharged"`
	TotalFeeChargesCharged     float64                  `json:"totalFeeChargesCharged"`
	TotalPenaltyChargesCharged float64                  `json:"totalPenaltyChargesCharged"`
	TotalWaived                float64                  `json:"totalWaived"`
	TotalWrittenOff            float64                  `json:"totalWrittenOff"`
	TotalRepaymentExpected     float64                  `json:"totalRepaymentExpected"`
	TotalRepayment             float64                  `json:"totalRepayment"`
	TotalPaidInAdvance         float64                  `json:"totalPaidInAdvance"`
	TotalPaidLate              float64                  `json:"totalPaidLate"`
	TotalOutstanding           float64                  `json:"totalOutstanding"`
	TotalCredits               float64                  `json:"totalCredits"`
	Periods                    []LoanSchedulePeriodData `json:"periods"`
}

type LoanSchedulePeriodData struct {
	Period                          int      `json:"period"`
	FromDate                        string   `json:"fromDate"`
	DueDate                         string   `json:"dueDate"`
	ObligationsMetOnDate            *string  `json:"obligationsMetOnDate,omitempty"`
	Complete                        bool     `json:"complete"`
	DaysInPeriod                    int      `json:"daysInPeriod"`
	PrincipalDisbursed              *float64 `json:"principalDisbursed,omitempty"`
	PrincipalOriginalDue            float64  `json:"principalOriginalDue"`
	PrincipalDue                    float64  `json:"principalDue"`
	PrincipalPaid                   float64  `json:"principalPaid"`
	PrincipalWrittenOff             float64  `json:"principalWrittenOff"`
	PrincipalOutstanding            float64  `json:"principalOutstanding"`
	PrincipalLoanBalanceOutstanding float64  `json:"principalLoanBalanceOutstanding"`
	InterestOriginalDue             float64  `json:"interestOriginalDue"`
	InterestDue                     float64  `json:"interestDue"`
	InterestPaid                    float64  `json:"interestPaid"`
	InterestWaived                  float64  `json:"interestWaived"`
	InterestWrittenOff              float64  `json:"interestWrittenOff"`
	InterestOutstanding             float64  `json:"interestOutstanding"`
	FeeChargesDue                   float64  `json:"feeChargesDue"`
	FeeChargesPaid                  float64  `json:"feeChargesPaid"`
	FeeChargesWaived                float64  `json:"feeChargesWaived"`
	FeeChargesWrittenOff            float64  `json:"feeChargesWrittenOff"`
	FeeChargesOutstanding           float64  `json:"feeChargesOutstanding"`
	PenaltyChargesDue               float64  `json:"penaltyChargesDue"`
	PenaltyChargesPaid              float64  `json:"penaltyChargesPaid"`
	PenaltyChargesWaived            float64  `json:"penaltyChargesWaived"`
	PenaltyChargesWrittenOff        float64  `json:"penaltyChargesWrittenOff"`
	PenaltyChargesOutstanding       float64  `json:"penaltyChargesOutstanding"`
	TotalOriginalDueForPeriod       float64  `json:"totalOriginalDueForPeriod"`
	TotalDueForPeriod               float64  `json:"totalDueForPeriod"`
	TotalPaidForPeriod              float64  `json:"totalPaidForPeriod"`
	TotalPaidInAdvanceForPeriod     float64  `json:"totalPaidInAdvanceForPeriod"`
	TotalPaidLateForPeriod          float64  `json:"totalPaidLateForPeriod"`
	TotalWaivedForPeriod            float64  `json:"totalWaivedForPeriod"`
	TotalWrittenOffForPeriod        float64  `json:"totalWrittenOffForPeriod"`
	TotalOutstandingForPeriod       float64  `json:"totalOutstandingForPeriod"`
	TotalOverdue                    float64  `json:"totalOverdue"`
	TotalActualCostOfLoanForPeriod  float64  `json:"totalActualCostOfLoanForPeriod"`
	TotalInstallmentAmountForPeriod float64  `json:"totalInstallmentAmountForPeriod"`
	TotalCredits                    float64  `json:"totalCredits"`
}

type LoanTransactionTypeData struct {
	ID           int64  `json:"id"`
	Code         string `json:"code"`
	Value        string `json:"value"`
	Disbursement bool   `json:"disbursement"`
	Repayment    bool   `json:"repayment"`
}

type LoanTransactionData struct {
	ID                     int64                   `json:"id"`
	LoanID                 int64                   `json:"loanId"`
	OfficeID               int64                   `json:"officeId"`
	Type                   LoanTransactionTypeData `json:"type"`
	Date                   string                  `json:"date"`
	Currency               CurrencyData            `json:"currency"`
	Amount                 float64                 `json:"amount"`
	NetDisbursalAmount     *float64                `json:"netDisbursalAmount,omitempty"`
	PrincipalPortion       float64                 `json:"principalPortion"`
	InterestPortion        float64                 `json:"interestPortion"`
	FeeChargesPortion      float64                 `json:"feeChargesPortion"`
	PenaltyChargesPortion  float64                 `json:"penaltyChargesPortion"`
	OverpaymentPortion     float64                 `json:"overpaymentPortion"`
	OutstandingLoanBalance float64                 `json:"outstandingLoanBalance"`
	ExternalID             *string                 `json:"externalId,omitempty"`
	SubmittedOnDate        string                  `json:"submittedOnDate"`
	ManuallyReversed       bool                    `json:"manuallyReversed"`
	Note                   *string                 `json:"note,omitempty"`
	PaymentTypeID          *int64                  `json:"paymentTypeId,omitempty"`
	AccountNumber          *string                 `json:"accountNumber,omitempty"`
	CheckNumber            *string                 `json:"checkNumber,omitempty"`
	ReceiptNumber          *string                 `json:"receiptNumber,omitempty"`
	BankNumber             *string                 `json:"bankNumber,omitempty"`
	RoutingCode            *string                 `json:"routingCode,omitempty"`
}

type LoanApplicationTemplateData struct {
	ProductOptions                       []LoanProductOption   `json:"productOptions,omitempty"`
	CurrencyOptions                      []CurrencyData        `json:"currencyOptions,omitempty"`
	LoanOfficerOptions                   []LoanOfficerOption   `json:"loanOfficerOptions,omitempty"`
	LoanPurposeOptions                   []LoanPurposeOption   `json:"loanPurposeOptions,omitempty"`
	FundOptions                          []FundOption          `json:"fundOptions,omitempty"`
	TermFrequencyTypeOptions             []core.EnumOptionData `json:"termFrequencyTypeOptions,omitempty"`
	RepaymentFrequencyTypeOptions        []core.EnumOptionData `json:"repaymentFrequencyTypeOptions,omitempty"`
	InterestRateFrequencyTypeOptions     []core.EnumOptionData `json:"interestRateFrequencyTypeOptions,omitempty"`
	AmortizationTypeOptions              []core.EnumOptionData `json:"amortizationTypeOptions,omitempty"`
	InterestTypeOptions                  []core.EnumOptionData `json:"interestTypeOptions,omitempty"`
	InterestCalculationPeriodTypeOptions []core.EnumOptionData `json:"interestCalculationPeriodTypeOptions,omitempty"`
	TransactionProcessingStrategyOptions []LoanProductOption   `json:"transactionProcessingStrategyOptions,omitempty"`
}

type LoanProductOption struct {
	ID                                int64                `json:"id"`
	Name                              string               `json:"name,omitempty"`
	ShortName                         string               `json:"shortName,omitempty"`
	Currency                          *CurrencyData        `json:"currency,omitempty"`
	Principal                         float64              `json:"principal,omitempty"`
	NumberOfRepayments                int                  `json:"numberOfRepayments,omitempty"`
	RepaymentEvery                    int                  `json:"repaymentEvery,omitempty"`
	RepaymentFrequencyType            *core.EnumOptionData `json:"repaymentFrequencyType,omitempty"`
	InterestRatePerPeriod             float64              `json:"interestRatePerPeriod,omitempty"`
	InterestRateFrequencyType         *core.EnumOptionData `json:"interestRateFrequencyType,omitempty"`
	AmortizationType                  *core.EnumOptionData `json:"amortizationType,omitempty"`
	InterestType                      *core.EnumOptionData `json:"interestType,omitempty"`
	InterestCalculationPeriodType     *core.EnumOptionData `json:"interestCalculationPeriodType,omitempty"`
	TransactionProcessingStrategyCode string               `json:"transactionProcessingStrategyCode,omitempty"`
	TransactionProcessingStrategyName string               `json:"transactionProcessingStrategyName,omitempty"`
}

type LoanOfficerOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
}

type LoanPurposeOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
}

type FundOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
}
