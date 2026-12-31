package data

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/loan/pkg/portfolio/loanproduct/domain"
)

// CurrencyData mirrors org.apache.fineract.organisation.monetary.data.CurrencyData.
type CurrencyData struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	DecimalPlaces int    `json:"decimalPlaces"`
	InMultiplesOf *int   `json:"inMultiplesOf,omitempty"`
	DisplaySymbol string `json:"displaySymbol,omitempty"`
	NameCode      string `json:"nameCode,omitempty"`
}

// FundData mirrors org.apache.fineract.portfolio.fund.data.FundData.
type FundData struct {
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
}

// LoanProductData mirrors org.apache.fineract.portfolio.loanproduct.data.LoanProductData
// for the supported product feature slice.
type LoanProductData struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	ShortName   string  `json:"shortName"`
	Description *string `json:"description,omitempty"`
	FundID      *int64  `json:"fundId,omitempty"`
	FundName    string  `json:"fundName,omitempty"`

	IncludeInBorrowerCycle bool    `json:"includeInBorrowerCycle"`
	UseBorrowerCycle       bool    `json:"useBorrowerCycle"`
	StartDate              *string `json:"startDate,omitempty"`
	CloseDate              *string `json:"closeDate,omitempty"`
	Status                 string  `json:"status,omitempty"`
	ExternalID             *string `json:"externalId,omitempty"`

	Currency                  CurrencyData        `json:"currency"`
	Principal                 float64             `json:"principal"`
	MinPrincipal              *float64            `json:"minPrincipal,omitempty"`
	MaxPrincipal              *float64            `json:"maxPrincipal,omitempty"`
	NumberOfRepayments        int                 `json:"numberOfRepayments"`
	MinNumberOfRepayments     *int                `json:"minNumberOfRepayments,omitempty"`
	MaxNumberOfRepayments     *int                `json:"maxNumberOfRepayments,omitempty"`
	RepaymentEvery            int                 `json:"repaymentEvery"`
	RepaymentFrequencyType    core.EnumOptionData `json:"repaymentFrequencyType"`
	FirstRepaymentDayOfMonth  *int                `json:"firstRepaymentDayOfMonth,omitempty"`
	SecondRepaymentDayOfMonth *int                `json:"secondRepaymentDayOfMonth,omitempty"`
	FixedLength               *int                `json:"fixedLength,omitempty"`
	InterestRatePerPeriod     float64             `json:"interestRatePerPeriod"`
	MinInterestRatePerPeriod  *float64            `json:"minInterestRatePerPeriod,omitempty"`
	MaxInterestRatePerPeriod  *float64            `json:"maxInterestRatePerPeriod,omitempty"`
	InterestRateFrequencyType core.EnumOptionData `json:"interestRateFrequencyType"`
	AnnualInterestRate        float64             `json:"annualInterestRate"`

	IsLinkedToFloatingInterestRates          bool `json:"isLinkedToFloatingInterestRates"`
	IsFloatingInterestRateCalculationAllowed bool `json:"isFloatingInterestRateCalculationAllowed"`

	AllowVariableInstallments bool `json:"allowVariableInstallments"`
	MinimumGap                *int `json:"minimumGap,omitempty"`
	MaximumGap                *int `json:"maximumGap,omitempty"`

	AmortizationType                             core.EnumOptionData `json:"amortizationType"`
	InterestType                                 core.EnumOptionData `json:"interestType"`
	InterestCalculationPeriodType                core.EnumOptionData `json:"interestCalculationPeriodType"`
	AllowPartialPeriodInterestCalculation        bool                `json:"allowPartialPeriodInterestCalculation"`
	InArrearsTolerance                           *float64            `json:"inArrearsTolerance,omitempty"`
	TransactionProcessingStrategyCode            string              `json:"transactionProcessingStrategyCode"`
	TransactionProcessingStrategyName            string              `json:"transactionProcessingStrategyName,omitempty"`
	GraceOnPrincipalPayment                      int                 `json:"graceOnPrincipalPayment"`
	RecurringMoratoriumOnPrincipalPeriods        int                 `json:"recurringMoratoriumOnPrincipalPeriods"`
	GraceOnInterestPayment                       int                 `json:"graceOnInterestPayment"`
	GraceOnInterestCharged                       int                 `json:"graceOnInterestCharged"`
	GraceOnArrearsAgeing                         int                 `json:"graceOnArrearsAgeing"`
	OverdueDaysForNPA                            *int                `json:"overdueDaysForNPA,omitempty"`
	DaysInMonthType                              core.EnumOptionData `json:"daysInMonthType"`
	DaysInYearType                               core.EnumOptionData `json:"daysInYearType"`
	IsInterestRecalculationEnabled               bool                `json:"isInterestRecalculationEnabled"`
	MinimumDaysBetweenDisbursalAndFirstRepayment *int                `json:"minimumDaysBetweenDisbursalAndFirstRepayment,omitempty"`
	CanDefineInstallmentAmount                   bool                `json:"canDefineInstallmentAmount"`
	InstallmentAmountInMultiplesOf               *int                `json:"installmentAmountInMultiplesOf,omitempty"`
	RepaymentStartDateType                       core.EnumOptionData `json:"repaymentStartDateType"`
	AccountingRule                               core.EnumOptionData `json:"accountingRule"`
	CanUseForTopup                               bool                `json:"canUseForTopup"`
	FixedPrincipalPercentagePerInstallment       *float64            `json:"fixedPrincipalPercentagePerInstallment,omitempty"`
	PrincipalThresholdForLastInstallment         float64             `json:"principalThresholdForLastInstallment"`

	MultiDisburseLoan                        bool     `json:"multiDisburseLoan"`
	MaxTrancheCount                          *int     `json:"maxTrancheCount,omitempty"`
	OutstandingLoanBalance                   *float64 `json:"outstandingLoanBalance,omitempty"`
	AllowFullTermForTranche                  bool     `json:"allowFullTermForTranche"`
	DisallowExpectedDisbursements            bool     `json:"disallowExpectedDisbursements"`
	AllowApprovedDisbursedAmountsOverApplied bool     `json:"allowApprovedDisbursedAmountsOverApplied"`
	OverAppliedCalculationType               *string  `json:"overAppliedCalculationType,omitempty"`
	OverAppliedNumber                        *int     `json:"overAppliedNumber,omitempty"`

	HoldGuaranteeFunds                          bool                         `json:"holdGuaranteeFunds"`
	ProductGuaranteeData                        *domain.ProductGuaranteeData `json:"productGuaranteeData,omitempty"`
	AccountMovesOutOfNPAOnlyOnArrearsCompletion bool                         `json:"accountMovesOutOfNPAOnlyOnArrearsCompletion"`

	EnableDownPayment                       bool     `json:"enableDownPayment"`
	DisbursedAmountPercentageForDownPayment *float64 `json:"disbursedAmountPercentageForDownPayment,omitempty"`
	EnableAutoRepaymentForDownPayment       bool     `json:"enableAutoRepaymentForDownPayment"`
	EnableAccrualActivityPosting            bool     `json:"enableAccrualActivityPosting"`
	IsEqualAmortization                     bool     `json:"isEqualAmortization"`

	DueDaysForRepaymentEvent          *int `json:"dueDaysForRepaymentEvent,omitempty"`
	OverDueDaysForRepaymentEvent      *int `json:"overDueDaysForRepaymentEvent,omitempty"`
	EnableInstallmentLevelDelinquency bool `json:"enableInstallmentLevelDelinquency"`

	AllowAttributeOverrides *domain.AttributeOverrides `json:"allowAttributeOverrides,omitempty"`
}

// LoanProductWithTemplate merges product fields with template options for
// GET /v1/loanproducts/{id}?template=true.
type LoanProductWithTemplate struct {
	LoanProductData
	LoanProductTemplateData
}

// LoanProductTemplateData is the dropdown and lookup payload returned by
// GET /v1/loanproducts/template and GET /v1/loanproducts/{id}?template=true.
type LoanProductTemplateData struct {
	FundOptions                          []FundData              `json:"fundOptions,omitempty"`
	CurrencyOptions                      []CurrencyData          `json:"currencyOptions,omitempty"`
	RepaymentFrequencyTypeOptions        []core.EnumOptionData   `json:"repaymentFrequencyTypeOptions,omitempty"`
	InterestRateFrequencyTypeOptions     []core.EnumOptionData   `json:"interestRateFrequencyTypeOptions,omitempty"`
	AmortizationTypeOptions              []core.EnumOptionData   `json:"amortizationTypeOptions,omitempty"`
	InterestTypeOptions                  []core.EnumOptionData   `json:"interestTypeOptions,omitempty"`
	InterestCalculationPeriodTypeOptions []core.EnumOptionData   `json:"interestCalculationPeriodTypeOptions,omitempty"`
	TransactionProcessingStrategyOptions []domain.StrategyOption `json:"transactionProcessingStrategyOptions,omitempty"`
	AccountingRuleOptions                []core.EnumOptionData   `json:"accountingRuleOptions,omitempty"`
	ValueConditionTypeOptions            []core.EnumOptionData   `json:"valueConditionTypeOptions,omitempty"`
	DaysInMonthTypeOptions               []core.EnumOptionData   `json:"daysInMonthTypeOptions,omitempty"`
	DaysInYearTypeOptions                []core.EnumOptionData   `json:"daysInYearTypeOptions,omitempty"`
	RepaymentStartDateTypeOptions        []core.EnumOptionData   `json:"repaymentStartDateTypeOptions,omitempty"`
}

func ToData(p *domain.LoanProduct, currency *CurrencyData, fundName string) LoanProductData {
	d := LoanProductData{
		ID: p.ID, Name: p.Name, ShortName: p.ShortName, Description: p.Description,
		FundID: p.FundID, FundName: fundName,
		IncludeInBorrowerCycle: p.IncludeInBorrowerCycle, UseBorrowerCycle: p.UseBorrowerCycle,
		StartDate: formatDate(p.StartDate), CloseDate: formatDate(p.CloseDate),
		Status: status(p), ExternalID: p.ExternalID,
		Principal: p.Principal, MinPrincipal: p.MinPrincipal, MaxPrincipal: p.MaxPrincipal,
		NumberOfRepayments: p.NumberOfRepayments, MinNumberOfRepayments: p.MinNumberRepayments,
		MaxNumberOfRepayments: p.MaxNumberRepayments, RepaymentEvery: p.RepaymentEvery,
		RepaymentFrequencyType:   domain.RepaymentFrequencyType(p.RepaymentFrequencyType),
		FirstRepaymentDayOfMonth: p.FirstRepaymentDayOfMonth, SecondRepaymentDayOfMonth: p.SecondRepaymentDayOfMonth,
		FixedLength:           p.FixedLength,
		InterestRatePerPeriod: p.InterestRatePerPeriod, MinInterestRatePerPeriod: p.MinInterestRatePerPeriod,
		MaxInterestRatePerPeriod:  p.MaxInterestRatePerPeriod,
		InterestRateFrequencyType: domain.InterestRateFrequencyType(p.InterestRateFrequencyType),
		AnnualInterestRate:        p.AnnualInterestRate,
		AllowVariableInstallments: p.AllowVariableInstallments, MinimumGap: p.MinimumGap, MaximumGap: p.MaximumGap,
		AmortizationType:                      domain.AmortizationType(p.AmortizationType),
		InterestType:                          domain.InterestType(p.InterestType),
		InterestCalculationPeriodType:         domain.InterestCalculationPeriodType(p.InterestCalculationPeriodType),
		AllowPartialPeriodInterestCalculation: p.AllowPartialPeriodInterestCalculation,
		InArrearsTolerance:                    p.InArrearsTolerance,
		TransactionProcessingStrategyCode:     p.TransactionProcessingStrategyCode,
		TransactionProcessingStrategyName:     p.TransactionProcessingStrategyName,
		GraceOnPrincipalPayment:               p.GraceOnPrincipalPayment,
		RecurringMoratoriumOnPrincipalPeriods: p.RecurringMoratoriumOnPrincipalPeriods,
		GraceOnInterestPayment:                p.GraceOnInterestPayment, GraceOnInterestCharged: p.GraceOnInterestCharged,
		GraceOnArrearsAgeing: p.GraceOnArrearsAgeing, OverdueDaysForNPA: p.OverdueDaysForNPA,
		DaysInMonthType:                              domain.DaysInMonthType(p.DaysInMonthType),
		DaysInYearType:                               domain.DaysInYearType(p.DaysInYearType),
		IsInterestRecalculationEnabled:               p.IsInterestRecalculationEnabled,
		MinimumDaysBetweenDisbursalAndFirstRepayment: p.MinimumDaysBetweenDisbursalAndFirstRepayment,
		CanDefineInstallmentAmount:                   p.CanDefineInstallmentAmount,
		InstallmentAmountInMultiplesOf:               p.InstallmentAmountInMultiplesOf,
		RepaymentStartDateType:                       domain.RepaymentStartDateType(p.RepaymentStartDateType),
		AccountingRule:                               domain.AccountingRuleType(p.AccountingRule),
		CanUseForTopup:                               p.CanUseForTopup,
		FixedPrincipalPercentagePerInstallment:       p.FixedPrincipalPercentagePerInstallment,
		PrincipalThresholdForLastInstallment:         p.PrincipalThresholdForLastInstallment,
		MultiDisburseLoan:                            p.MultiDisburseLoan, MaxTrancheCount: p.MaxTrancheCount,
		OutstandingLoanBalance: p.OutstandingLoanBalance, AllowFullTermForTranche: p.AllowFullTermForTranche,
		DisallowExpectedDisbursements:            p.DisallowExpectedDisbursements,
		AllowApprovedDisbursedAmountsOverApplied: p.AllowApprovedDisbursedAmountsOverApplied,
		OverAppliedCalculationType:               p.OverAppliedCalculationType, OverAppliedNumber: p.OverAppliedNumber,
		HoldGuaranteeFunds:                          p.HoldGuaranteeFunds,
		AccountMovesOutOfNPAOnlyOnArrearsCompletion: p.AccountMovesOutOfNPAOnlyOnArrearsCompletion,
		EnableDownPayment:                           p.EnableDownPayment,
		DisbursedAmountPercentageForDownPayment:     p.DisbursedAmountPercentageForDownPayment,
		EnableAutoRepaymentForDownPayment:           p.EnableAutoRepaymentForDownPayment,
		EnableAccrualActivityPosting:                p.EnableAccrualActivityPosting,
		IsEqualAmortization:                         p.IsEqualAmortization,
		DueDaysForRepaymentEvent:                    p.DueDaysForRepaymentEvent,
		OverDueDaysForRepaymentEvent:                p.OverDueDaysForRepaymentEvent,
		EnableInstallmentLevelDelinquency:           p.EnableInstallmentLevelDelinquency,
		AllowAttributeOverrides:                     &p.AllowAttributeOverrides,
	}
	if currency != nil {
		d.Currency = *currency
	} else {
		d.Currency = CurrencyData{Code: p.CurrencyCode, DecimalPlaces: p.DigitsAfterDecimal, InMultiplesOf: p.InMultiplesOf}
	}
	if p.HoldGuaranteeFunds {
		d.ProductGuaranteeData = &domain.ProductGuaranteeData{
			MandatoryGuarantee:            p.MandatoryGuarantee,
			MinimumGuaranteeFromOwnFunds:  p.MinimumGuaranteeFromOwnFunds,
			MinimumGuaranteeFromGuarantor: p.MinimumGuaranteeFromGuarantor,
		}
	}
	return d
}

func formatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}

func status(p *domain.LoanProduct) string {
	if p.CloseDate != nil && p.CloseDate.Before(time.Now()) {
		return "Closed"
	}
	return "Active"
}
