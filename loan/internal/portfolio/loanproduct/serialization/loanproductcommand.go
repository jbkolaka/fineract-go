package serialization

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// LoanProductCommand is the supported subset of the Fineract loan product JSON payload.
// Pointer fields keep the distinction between an absent parameter and a provided value.
type LoanProductCommand struct {
	Name        *string `json:"name"`
	ShortName   *string `json:"shortName"`
	Description *string `json:"description"`
	ExternalID  *string `json:"externalId"`
	FundID      *int64  `json:"fundId"`

	IncludeInBorrowerCycle *bool      `json:"includeInBorrowerCycle"`
	UseBorrowerCycle       *bool      `json:"useBorrowerCycle"`
	StartDate              *time.Time `json:"-"`
	CloseDate              *time.Time `json:"-"`
	StartDateRaw           *string    `json:"startDate"`
	CloseDateRaw           *string    `json:"closeDate"`

	CurrencyCode       *string `json:"currencyCode"`
	DigitsAfterDecimal *int    `json:"digitsAfterDecimal"`
	InMultiplesOf      *int    `json:"inMultiplesOf"`

	Principal                 *float64 `json:"principal"`
	MinPrincipal              *float64 `json:"minPrincipal"`
	MaxPrincipal              *float64 `json:"maxPrincipal"`
	NumberOfRepayments        *int     `json:"numberOfRepayments"`
	MinNumberRepayments       *int     `json:"minNumberOfRepayments"`
	MaxNumberRepayments       *int     `json:"maxNumberOfRepayments"`
	RepaymentEvery            *int     `json:"repaymentEvery"`
	RepaymentFrequencyType    *int     `json:"repaymentFrequencyType"`
	FirstRepaymentDayOfMonth  *int     `json:"firstRepaymentDayOfMonth"`
	SecondRepaymentDayOfMonth *int     `json:"secondRepaymentDayOfMonth"`
	FixedLength               *int     `json:"fixedLength"`

	InterestRatePerPeriod     *float64 `json:"interestRatePerPeriod"`
	MinInterestRatePerPeriod  *float64 `json:"minInterestRatePerPeriod"`
	MaxInterestRatePerPeriod  *float64 `json:"maxInterestRatePerPeriod"`
	InterestRateFrequencyType *int     `json:"interestRateFrequencyType"`

	AmortizationType                      *int     `json:"amortizationType"`
	InterestType                          *int     `json:"interestType"`
	InterestCalculationPeriodType         *int     `json:"interestCalculationPeriodType"`
	AllowPartialPeriodInterestCalculation *bool    `json:"allowPartialPeriodInterestCalculation"`
	InArrearsTolerance                    *float64 `json:"inArrearsTolerance"`

	TransactionProcessingStrategyCode *string `json:"transactionProcessingStrategyCode"`

	GraceOnPrincipalPayment               *int `json:"graceOnPrincipalPayment"`
	RecurringMoratoriumOnPrincipalPeriods *int `json:"recurringMoratoriumOnPrincipalPeriods"`
	GraceOnInterestPayment                *int `json:"graceOnInterestPayment"`
	GraceOnInterestCharged                *int `json:"graceOnInterestCharged"`
	GraceOnArrearsAgeing                  *int `json:"graceOnArrearsAgeing"`
	OverdueDaysForNPA                     *int `json:"overdueDaysForNPA"`

	DaysInMonthType                              *int  `json:"daysInMonthType"`
	DaysInYearType                               *int  `json:"daysInYearType"`
	IsInterestRecalculationEnabled               *bool `json:"isInterestRecalculationEnabled"`
	MinimumDaysBetweenDisbursalAndFirstRepayment *int  `json:"minimumDaysBetweenDisbursalAndFirstRepayment"`
	CanDefineInstallmentAmount                   *bool `json:"canDefineInstallmentAmount"`
	InstallmentAmountInMultiplesOf               *int  `json:"installmentAmountInMultiplesOf"`
	RepaymentStartDateType                       *int  `json:"repaymentStartDateType"`
	AccountingRule                               *int  `json:"accountingRule"`

	CanUseForTopup                         *bool    `json:"canUseForTopup"`
	FixedPrincipalPercentagePerInstallment *float64 `json:"fixedPrincipalPercentagePerInstallment"`
	PrincipalThresholdForLastInstallment   *float64 `json:"principalThresholdForLastInstallment"`

	MultiDisburseLoan                        *bool    `json:"multiDisburseLoan"`
	MaxTrancheCount                          *int     `json:"maxTrancheCount"`
	OutstandingLoanBalance                   *float64 `json:"outstandingLoanBalance"`
	AllowFullTermForTranche                  *bool    `json:"allowFullTermForTranche"`
	DisallowExpectedDisbursements            *bool    `json:"disallowExpectedDisbursements"`
	AllowApprovedDisbursedAmountsOverApplied *bool    `json:"allowApprovedDisbursedAmountsOverApplied"`
	OverAppliedCalculationType               *string  `json:"overAppliedCalculationType"`
	OverAppliedNumber                        *int     `json:"overAppliedNumber"`

	HoldGuaranteeFunds            *bool    `json:"holdGuaranteeFunds"`
	MandatoryGuarantee            *float64 `json:"mandatoryGuarantee"`
	MinimumGuaranteeFromOwnFunds  *float64 `json:"minimumGuaranteeFromOwnFunds"`
	MinimumGuaranteeFromGuarantor *float64 `json:"minimumGuaranteeFromGuarantor"`

	AccountMovesOutOfNPAOnlyOnArrearsCompletion *bool `json:"accountMovesOutOfNPAOnlyOnArrearsCompletion"`
	AllowVariableInstallments                   *bool `json:"allowVariableInstallments"`
	MinimumGap                                  *int  `json:"minimumGap"`
	MaximumGap                                  *int  `json:"maximumGap"`

	EnableDownPayment                       *bool    `json:"enableDownPayment"`
	DisbursedAmountPercentageForDownPayment *float64 `json:"disbursedAmountPercentageForDownPayment"`
	EnableAutoRepaymentForDownPayment       *bool    `json:"enableAutoRepaymentForDownPayment"`
	EnableAccrualActivityPosting            *bool    `json:"enableAccrualActivityPosting"`
	IsEqualAmortization                     *bool    `json:"isEqualAmortization"`

	DueDaysForRepaymentEvent          *int  `json:"dueDaysForRepaymentEvent"`
	OverDueDaysForRepaymentEvent      *int  `json:"overDueDaysForRepaymentEvent"`
	EnableInstallmentLevelDelinquency *bool `json:"enableInstallmentLevelDelinquency"`

	AllowAttributeOverrides *AllowAttributeOverridesCommand `json:"allowAttributeOverrides"`

	Locale     string `json:"locale"`
	DateFormat string `json:"dateFormat"`
}

type AllowAttributeOverridesCommand struct {
	AmortizationType                   *bool `json:"amortizationType"`
	InterestType                       *bool `json:"interestType"`
	TransactionProcessingStrategyCode  *bool `json:"transactionProcessingStrategyCode"`
	InterestCalculationPeriodType      *bool `json:"interestCalculationPeriodType"`
	InArrearsTolerance                 *bool `json:"inArrearsTolerance"`
	RepaymentEvery                     *bool `json:"repaymentEvery"`
	GraceOnPrincipalAndInterestPayment *bool `json:"graceOnPrincipalAndInterestPayment"`
	GraceOnArrearsAgeing               *bool `json:"graceOnArrearsAgeing"`
}

var supportedParameters = map[string]bool{
	"name": true, "shortName": true, "description": true, "externalId": true, "fundId": true,
	"includeInBorrowerCycle": true, "useBorrowerCycle": true, "startDate": true, "closeDate": true,
	"currencyCode": true, "digitsAfterDecimal": true, "inMultiplesOf": true,
	"principal": true, "minPrincipal": true, "maxPrincipal": true,
	"numberOfRepayments": true, "minNumberOfRepayments": true, "maxNumberOfRepayments": true,
	"repaymentEvery": true, "repaymentFrequencyType": true, "firstRepaymentDayOfMonth": true,
	"secondRepaymentDayOfMonth": true, "fixedLength": true,
	"interestRatePerPeriod": true, "minInterestRatePerPeriod": true, "maxInterestRatePerPeriod": true,
	"interestRateFrequencyType": true, "amortizationType": true, "interestType": true,
	"interestCalculationPeriodType": true, "allowPartialPeriodInterestCalculation": true,
	"inArrearsTolerance": true, "transactionProcessingStrategyCode": true,
	"graceOnPrincipalPayment": true, "recurringMoratoriumOnPrincipalPeriods": true,
	"graceOnInterestPayment": true, "graceOnInterestCharged": true, "graceOnArrearsAgeing": true,
	"overdueDaysForNPA": true, "daysInMonthType": true, "daysInYearType": true,
	"isInterestRecalculationEnabled": true, "minimumDaysBetweenDisbursalAndFirstRepayment": true,
	"canDefineInstallmentAmount": true, "installmentAmountInMultiplesOf": true,
	"repaymentStartDateType": true, "accountingRule": true, "canUseForTopup": true,
	"fixedPrincipalPercentagePerInstallment": true, "principalThresholdForLastInstallment": true,
	"multiDisburseLoan": true, "maxTrancheCount": true, "outstandingLoanBalance": true,
	"allowFullTermForTranche": true, "disallowExpectedDisbursements": true,
	"allowApprovedDisbursedAmountsOverApplied": true, "overAppliedCalculationType": true,
	"overAppliedNumber": true, "holdGuaranteeFunds": true, "mandatoryGuarantee": true,
	"minimumGuaranteeFromOwnFunds": true, "minimumGuaranteeFromGuarantor": true,
	"accountMovesOutOfNPAOnlyOnArrearsCompletion": true, "allowVariableInstallments": true,
	"minimumGap": true, "maximumGap": true, "enableDownPayment": true,
	"disbursedAmountPercentageForDownPayment": true, "enableAutoRepaymentForDownPayment": true,
	"enableAccrualActivityPosting": true, "isEqualAmortization": true,
	"dueDaysForRepaymentEvent": true, "overDueDaysForRepaymentEvent": true,
	"enableInstallmentLevelDelinquency": true, "allowAttributeOverrides": true,
	"locale": true, "dateFormat": true,
}

// ParseLoanProductCommand decodes the JSON body, rejects unsupported parameters and
// parses the Fineract dates. Validation of values is done by LoanProductDataValidator.
func ParseLoanProductCommand(cmd *core.JsonCommand) (LoanProductCommand, error) {
	if err := cmd.CheckForUnsupportedParameters(supportedParameters); err != nil {
		return LoanProductCommand{}, err
	}
	var c LoanProductCommand
	if err := json.Unmarshal([]byte(cmd.JSON), &c); err != nil {
		return c, &core.InvalidJsonException{}
	}
	c.Locale = strings.TrimSpace(c.Locale)
	c.DateFormat = strings.TrimSpace(c.DateFormat)
	var err error
	if c.StartDate, err = cmd.LocalDate("startDate"); err != nil {
		return c, err
	}
	if c.CloseDate, err = cmd.LocalDate("closeDate"); err != nil {
		return c, err
	}
	return c, nil
}
