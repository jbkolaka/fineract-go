package serialization

import (
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/loan/pkg/portfolio/loanproduct/domain"
)

const resourceName = "loanproduct"

// LoanProductDataValidator mirrors the create/update validations of
// org.apache.fineract.portfolio.loanproduct.serialization.LoanProductDataValidator
// for the supported parameter subset.
type LoanProductDataValidator struct{}

func NewLoanProductDataValidator() *LoanProductDataValidator {
	return &LoanProductDataValidator{}
}

func newBuilder() *core.DataValidatorBuilder {
	return core.NewDataValidatorBuilder(nil).Resource(resourceName)
}

func booleanNotBlank(b *core.DataValidatorBuilder, name string, v *bool) {
	if v == nil {
		b = b.Reset()
		b.Parameter(name).Value(nil).NotNull()
	} else {
		b = b.Reset()
		b.Parameter(name).Value(*v).TrueOrFalseRequired(*v)
	}
}

func greaterThanZeroAmount(b *core.DataValidatorBuilder, name string, v *float64) {
	if v != nil && *v <= 0 {
		b = b.Reset()
		b.Parameter(name).Value(*v).FailWithExactCodeAndMessage(
			"validation.msg."+resourceName+"."+name+".not.greater.than.zero",
			"The parameter `"+name+"` must be greater than 0.", *v, 0)
	}
}

func zeroOrPositiveAmount(b *core.DataValidatorBuilder, name string, v *float64) {
	if v != nil && *v < 0 {
		b = b.Reset()
		b.Parameter(name).Value(*v).FailWithExactCodeAndMessage(
			"validation.msg."+resourceName+"."+name+".not.zero.or.greater",
			"The parameter `"+name+"` must be greater than or equal to 0.", *v, 0)
	}
}

func integerZeroOrGreater(b *core.DataValidatorBuilder, name string, v *int) {
	if v != nil && *v < 0 {
		b = b.Reset()
		b.Parameter(name).Value(*v).FailWithExactCodeAndMessage(
			"validation.msg."+resourceName+"."+name+".not.zero.or.greater",
			"The parameter `"+name+"` must be zero or greater.", *v, 0)
	}
}

func positiveAmount(b *core.DataValidatorBuilder, name string, v *float64, ignoreNull bool) {
	if v == nil {
		if !ignoreNull {
			b = b.Reset()
			b.Parameter(name).Value(nil).NotNull()
		}
		return
	}
	greaterThanZeroAmount(b, name, v)
}

func positiveInteger(b *core.DataValidatorBuilder, name string, v *int, ignoreNull bool) {
	if v == nil {
		if !ignoreNull {
			b = b.Reset()
			b.Parameter(name).Value(nil).NotNull()
		}
		return
	}
	if *v <= 0 {
		b = b.Reset()
		b.Parameter(name).Value(*v).FailWithExactCodeAndMessage(
			"validation.msg."+resourceName+"."+name+".not.greater.than.zero",
			"The parameter `"+name+"` must be greater than 0.", *v, 0)
	}
}

func (v *LoanProductDataValidator) ValidateForCreate(c LoanProductCommand) error {
	return v.validate(c, nil, false)
}

func (v *LoanProductDataValidator) ValidateForUpdate(c LoanProductCommand, existing *domain.LoanProduct) error {
	return v.validate(c, existing, true)
}

func (v *LoanProductDataValidator) validate(c LoanProductCommand, existing *domain.LoanProduct, update bool) error {
	b := newBuilder()
	required := !update

	if required || c.Name != nil {
		b = b.Reset()
		b.Parameter("name").Value(c.Name).NotBlank().NotExceedingLengthOf(100)
	}
	if required || c.ShortName != nil {
		b = b.Reset()
		b.Parameter("shortName").Value(c.ShortName).NotBlank().NotExceedingLengthOf(8)
	}
	if c.Description != nil {
		b = b.Reset()
		b.Parameter("description").Value(c.Description).IgnoreIfNull().NotExceedingLengthOf(500)
	}
	if c.FundID != nil && *c.FundID <= 0 {
		b = b.Reset()
		b.Parameter("fundId").Value(*c.FundID).LongGreaterThanZero()
	}
	if c.IncludeInBorrowerCycle != nil {
		b = b.Reset()
		b.Parameter("includeInBorrowerCycle").Value(*c.IncludeInBorrowerCycle).TrueOrFalseRequired(*c.IncludeInBorrowerCycle)
	}
	if c.UseBorrowerCycle != nil {
		b = b.Reset()
		b.Parameter("useBorrowerCycle").Value(*c.UseBorrowerCycle).TrueOrFalseRequired(*c.UseBorrowerCycle)
	}

	if required || c.CurrencyCode != nil {
		b = b.Reset()
		b.Parameter("currencyCode").Value(c.CurrencyCode).NotBlank().NotExceedingLengthOf(3)
	}
	if required || c.DigitsAfterDecimal != nil {
		b = b.Reset()
		b.Parameter("digitsAfterDecimal").Value(c.DigitsAfterDecimal).NotNull().InMinMaxRange(0, 6)
	}
	if c.InMultiplesOf != nil {
		integerZeroOrGreater(b, "inMultiplesOf", c.InMultiplesOf)
	}
	if required || c.Principal != nil {
		positiveAmount(b, "principal", c.Principal, false)
	}
	positiveAmount(b, "minPrincipal", c.MinPrincipal, true)
	positiveAmount(b, "maxPrincipal", c.MaxPrincipal, true)

	if required || c.NumberOfRepayments != nil {
		positiveInteger(b, "numberOfRepayments", c.NumberOfRepayments, false)
	}
	positiveInteger(b, "minNumberOfRepayments", c.MinNumberRepayments, true)
	positiveInteger(b, "maxNumberOfRepayments", c.MaxNumberRepayments, true)

	if required || c.RepaymentEvery != nil {
		positiveInteger(b, "repaymentEvery", c.RepaymentEvery, false)
	}
	if c.RepaymentFrequencyType != nil {
		b = b.Reset()
		b.Parameter("repaymentFrequencyType").Value(*c.RepaymentFrequencyType).InMinMaxRange(0, 6)
		if !isSupportedRepaymentFrequency(*c.RepaymentFrequencyType) {
			b = b.Reset()
			b.Parameter("repaymentFrequencyType").Value(*c.RepaymentFrequencyType).FailWithCode("not.supported")
		}
	} else if required {
		b = b.Reset()
		b.Parameter("repaymentFrequencyType").Value(nil).NotNull()
	}
	if c.FixedLength != nil {
		positiveInteger(b, "fixedLength", c.FixedLength, true)
	}

	// Semi-monthly due days follow SemiMonthlyDueDaysValidator.
	firstDaySet := c.FirstRepaymentDayOfMonth != nil
	secondDaySet := c.SecondRepaymentDayOfMonth != nil
	if firstDaySet || secondDaySet {
		first := c.FirstRepaymentDayOfMonth
		second := c.SecondRepaymentDayOfMonth
		b = b.Reset()
		b.Parameter("firstRepaymentDayOfMonth").Value(first).NotNull().InMinMaxRange(1, 27)
		b = b.Reset()
		b.Parameter("secondRepaymentDayOfMonth").Value(second).NotNull().InMinMaxRange(2, 31)
		if first != nil && second != nil && *second <= *first {
			b = b.Reset()
			b.Parameter("secondRepaymentDayOfMonth").Value(*second).FailWithCode("must.be.greater.than.first.repayment.day.of.month")
		}
		freq := domain.FrequencyMonths
		if c.RepaymentFrequencyType != nil {
			freq = *c.RepaymentFrequencyType
		} else if existing != nil {
			freq = existing.RepaymentFrequencyType
		}
		if freq != domain.FrequencySemiMonthly {
			param := "firstRepaymentDayOfMonth"
			if !firstDaySet {
				param = "secondRepaymentDayOfMonth"
			}
			b = b.Reset()
			b.Parameter(param).Value(first).FailWithCode("supported.only.for.semi.monthly.repayment.frequency")
		}
	} else if c.RepaymentFrequencyType != nil && *c.RepaymentFrequencyType == domain.FrequencySemiMonthly {
		// Creating or changing to semi-monthly always requires both due days.
		changing := existing == nil || existing.RepaymentFrequencyType != domain.FrequencySemiMonthly
		if changing {
			b = b.Reset()
			b.Parameter("firstRepaymentDayOfMonth").Value(nil).NotNull()
			b = b.Reset()
			b.Parameter("secondRepaymentDayOfMonth").Value(nil).NotNull()
		}
	}
	repayEvery := c.RepaymentEvery
	if repayEvery == nil && existing != nil {
		repayEvery = &existing.RepaymentEvery
	}
	freq := c.RepaymentFrequencyType
	if freq == nil && existing != nil {
		freq = &existing.RepaymentFrequencyType
	}
	if freq != nil && *freq == domain.FrequencySemiMonthly && repayEvery != nil && *repayEvery != 1 {
		b = b.Reset()
		b.Parameter("repaymentEvery").Value(*repayEvery).FailWithCode("must.be.one.for.semi.monthly.repayment.frequency")
	}

	if required || c.InterestRatePerPeriod != nil {
		positiveAmount(b, "interestRatePerPeriod", c.InterestRatePerPeriod, false)
	}
	positiveAmount(b, "minInterestRatePerPeriod", c.MinInterestRatePerPeriod, true)
	positiveAmount(b, "maxInterestRatePerPeriod", c.MaxInterestRatePerPeriod, true)
	if c.InterestRateFrequencyType != nil {
		b = b.Reset()
		b.Parameter("interestRateFrequencyType").Value(*c.InterestRateFrequencyType).InMinMaxRange(2, 4)
	} else if required {
		b = b.Reset()
		b.Parameter("interestRateFrequencyType").Value(nil).NotNull()
	}

	if required || c.AmortizationType != nil {
		b = b.Reset()
		b.Parameter("amortizationType").Value(c.AmortizationType).NotNull().InMinMaxRange(0, 1)
	}
	if required || c.InterestType != nil {
		b = b.Reset()
		b.Parameter("interestType").Value(c.InterestType).NotNull().InMinMaxRange(0, 1)
	}
	if required || c.InterestCalculationPeriodType != nil {
		b = b.Reset()
		b.Parameter("interestCalculationPeriodType").Value(c.InterestCalculationPeriodType).NotNull().InMinMaxRange(0, 1)
	}
	if c.AllowPartialPeriodInterestCalculation != nil {
		b = b.Reset()
		b.Parameter("allowPartialPeriodInterestCalculation").Value(*c.AllowPartialPeriodInterestCalculation).
			TrueOrFalseRequired(*c.AllowPartialPeriodInterestCalculation)
	}
	if c.InArrearsTolerance != nil {
		zeroOrPositiveAmount(b, "inArrearsTolerance", c.InArrearsTolerance)
	}

	if c.TransactionProcessingStrategyCode == nil {
		if required {
			b = b.Reset()
			b.Parameter("transactionProcessingStrategyCode").Value(nil).NotBlank()
		}
	} else if strings.TrimSpace(*c.TransactionProcessingStrategyCode) == "" {
		b = b.Reset()
		b.Parameter("transactionProcessingStrategyCode").Value(c.TransactionProcessingStrategyCode).NotBlank()
	} else if _, ok := domain.FindStrategy(strings.TrimSpace(*c.TransactionProcessingStrategyCode)); !ok {
		code := strings.TrimSpace(*c.TransactionProcessingStrategyCode)
		return &core.ResourceNotFoundException{
			GlobalisationMessageCode: "error.msg.transactions.processing.strategy.code.invalid",
			DefaultUserMessage:       "Loan transaction processing strategy with code " + code + " does not exist",
			Args:                     []any{code},
		}
	}

	for _, g := range []struct {
		name string
		val  *int
	}{
		{"graceOnPrincipalPayment", c.GraceOnPrincipalPayment},
		{"recurringMoratoriumOnPrincipalPeriods", c.RecurringMoratoriumOnPrincipalPeriods},
		{"graceOnInterestPayment", c.GraceOnInterestPayment},
		{"graceOnInterestCharged", c.GraceOnInterestCharged},
		{"graceOnArrearsAgeing", c.GraceOnArrearsAgeing},
		{"overdueDaysForNPA", c.OverdueDaysForNPA},
	} {
		if g.val != nil {
			integerZeroOrGreater(b, g.name, g.val)
		}
	}

	if required || c.DaysInMonthType != nil {
		b = b.Reset()
		b.Parameter("daysInMonthType").Value(c.DaysInMonthType).NotNull()
		if c.DaysInMonthType != nil && !isDaysInMonth(*c.DaysInMonthType) {
			b = b.Reset()
			b.Parameter("daysInMonthType").Value(*c.DaysInMonthType).FailWithCode("not.supported")
		}
	}
	if required || c.DaysInYearType != nil {
		b = b.Reset()
		b.Parameter("daysInYearType").Value(c.DaysInYearType).NotNull()
		if c.DaysInYearType != nil && !isDaysInYear(*c.DaysInYearType) {
			b = b.Reset()
			b.Parameter("daysInYearType").Value(*c.DaysInYearType).FailWithCode("not.supported")
		}
	}
	if required || c.IsInterestRecalculationEnabled != nil {
		booleanNotBlank(b, "isInterestRecalculationEnabled", c.IsInterestRecalculationEnabled)
	}
	if c.MinimumDaysBetweenDisbursalAndFirstRepayment != nil {
		positiveInteger(b, "minimumDaysBetweenDisbursalAndFirstRepayment", c.MinimumDaysBetweenDisbursalAndFirstRepayment, true)
	}
	if c.CanDefineInstallmentAmount != nil {
		b = b.Reset()
		b.Parameter("canDefineInstallmentAmount").Value(*c.CanDefineInstallmentAmount).TrueOrFalseRequired(*c.CanDefineInstallmentAmount)
	}
	if c.InstallmentAmountInMultiplesOf != nil {
		integerZeroOrGreater(b, "installmentAmountInMultiplesOf", c.InstallmentAmountInMultiplesOf)
	}
	if c.RepaymentStartDateType != nil {
		b = b.Reset()
		b.Parameter("repaymentStartDateType").Value(*c.RepaymentStartDateType).InMinMaxRange(1, 2)
	}
	if required || c.AccountingRule != nil {
		b = b.Reset()
		b.Parameter("accountingRule").Value(c.AccountingRule).NotNull()
		if c.AccountingRule != nil && (*c.AccountingRule < 1 || *c.AccountingRule > 4) {
			b = b.Reset()
			b.Parameter("accountingRule").Value(*c.AccountingRule).InMinMaxRange(1, 4)
		}
	}
	if c.CanUseForTopup != nil {
		b = b.Reset()
		b.Parameter("canUseForTopup").Value(*c.CanUseForTopup).TrueOrFalseRequired(*c.CanUseForTopup)
	}
	if c.FixedPrincipalPercentagePerInstallment != nil {
		zeroOrPositiveAmount(b, "fixedPrincipalPercentagePerInstallment", c.FixedPrincipalPercentagePerInstallment)
	}
	if c.PrincipalThresholdForLastInstallment != nil {
		zeroOrPositiveAmount(b, "principalThresholdForLastInstallment", c.PrincipalThresholdForLastInstallment)
	}
	for _, optBool := range []struct {
		name string
		val  *bool
	}{
		{"multiDisburseLoan", c.MultiDisburseLoan},
		{"allowFullTermForTranche", c.AllowFullTermForTranche},
		{"disallowExpectedDisbursements", c.DisallowExpectedDisbursements},
		{"allowApprovedDisbursedAmountsOverApplied", c.AllowApprovedDisbursedAmountsOverApplied},
		{"holdGuaranteeFunds", c.HoldGuaranteeFunds},
		{"accountMovesOutOfNPAOnlyOnArrearsCompletion", c.AccountMovesOutOfNPAOnlyOnArrearsCompletion},
		{"allowVariableInstallments", c.AllowVariableInstallments},
		{"enableDownPayment", c.EnableDownPayment},
		{"enableAutoRepaymentForDownPayment", c.EnableAutoRepaymentForDownPayment},
		{"enableAccrualActivityPosting", c.EnableAccrualActivityPosting},
		{"isEqualAmortization", c.IsEqualAmortization},
		{"enableInstallmentLevelDelinquency", c.EnableInstallmentLevelDelinquency},
	} {
		if optBool.val != nil {
			b = b.Reset()
			b.Parameter(optBool.name).Value(*optBool.val).TrueOrFalseRequired(*optBool.val)
		}
	}
	if c.MaxTrancheCount != nil {
		positiveInteger(b, "maxTrancheCount", c.MaxTrancheCount, true)
	}
	if c.OutstandingLoanBalance != nil {
		zeroOrPositiveAmount(b, "outstandingLoanBalance", c.OutstandingLoanBalance)
	}
	if c.OverAppliedCalculationType != nil {
		b = b.Reset()
		b.Parameter("overAppliedCalculationType").Value(c.OverAppliedCalculationType).IgnoreIfNull().NotExceedingLengthOf(50)
	}
	if c.OverAppliedNumber != nil {
		integerZeroOrGreater(b, "overAppliedNumber", c.OverAppliedNumber)
	}
	if c.MandatoryGuarantee != nil {
		positiveAmount(b, "mandatoryGuarantee", c.MandatoryGuarantee, true)
	}
	if c.MinimumGuaranteeFromOwnFunds != nil {
		zeroOrPositiveAmount(b, "minimumGuaranteeFromOwnFunds", c.MinimumGuaranteeFromOwnFunds)
	}
	if c.MinimumGuaranteeFromGuarantor != nil {
		zeroOrPositiveAmount(b, "minimumGuaranteeFromGuarantor", c.MinimumGuaranteeFromGuarantor)
	}
	if c.MinimumGap != nil {
		positiveInteger(b, "minimumGap", c.MinimumGap, true)
	}
	if c.MaximumGap != nil {
		positiveInteger(b, "maximumGap", c.MaximumGap, true)
	}
	if c.DisbursedAmountPercentageForDownPayment != nil {
		zeroOrPositiveAmount(b, "disbursedAmountPercentageForDownPayment", c.DisbursedAmountPercentageForDownPayment)
	}
	if c.DueDaysForRepaymentEvent != nil {
		integerZeroOrGreater(b, "dueDaysForRepaymentEvent", c.DueDaysForRepaymentEvent)
	}
	if c.OverDueDaysForRepaymentEvent != nil {
		integerZeroOrGreater(b, "overDueDaysForRepaymentEvent", c.OverDueDaysForRepaymentEvent)
	}

	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}

	merged := mergeForRules(c, existing)
	if err := validateConsistency(merged); err != nil {
		return err
	}
	return nil
}

func isSupportedRepaymentFrequency(v int) bool {
	switch v {
	case domain.FrequencyDays, domain.FrequencyWeeks, domain.FrequencyMonths, domain.FrequencyYears, domain.FrequencySemiMonthly:
		return true
	default:
		return false
	}
}

func isDaysInMonth(v int) bool {
	return v == domain.DaysInMonthActual || v == domain.DaysInMonth30
}

func isDaysInYear(v int) bool {
	switch v {
	case domain.DaysInYearActual, domain.DaysInYear360, domain.DaysInYear364, domain.DaysInYear365:
		return true
	default:
		return false
	}
}

// mergedValues holds the effective values after applying an update to an existing product.
type mergedValues struct {
	principal, minPrincipal, maxPrincipal          *float64
	numberOfRepayments, minNumber, maxNumber       *int
	interestRate, minInterestRate, maxInterestRate *float64
	dateBefore                                     bool
	multiDisburse                                  bool
	disallowExpected                               bool
	allowOverApplied                               bool
	overAppliedType                                string
	overAppliedNumber                              *int
	holdGuaranteeFunds                             bool
	mandatoryGuarantee                             *float64
	minOwnFunds                                    *float64
	minGuarantor                                   *float64
	allowVariable                                  bool
	minGap, maxGap                                 *int
	enableDownPayment                              bool
	downPaymentPct                                 *float64
}

func mergeForRules(c LoanProductCommand, existing *domain.LoanProduct) mergedValues {
	m := mergedValues{
		principal: c.Principal, minPrincipal: c.MinPrincipal, maxPrincipal: c.MaxPrincipal,
		numberOfRepayments: c.NumberOfRepayments, minNumber: c.MinNumberRepayments, maxNumber: c.MaxNumberRepayments,
		interestRate: c.InterestRatePerPeriod, minInterestRate: c.MinInterestRatePerPeriod, maxInterestRate: c.MaxInterestRatePerPeriod,
		multiDisburse:      ptrBool(c.MultiDisburseLoan),
		disallowExpected:   ptrBool(c.DisallowExpectedDisbursements),
		allowOverApplied:   ptrBool(c.AllowApprovedDisbursedAmountsOverApplied),
		holdGuaranteeFunds: ptrBool(c.HoldGuaranteeFunds),
		mandatoryGuarantee: c.MandatoryGuarantee, minOwnFunds: c.MinimumGuaranteeFromOwnFunds, minGuarantor: c.MinimumGuaranteeFromGuarantor,
		allowVariable: ptrBool(c.AllowVariableInstallments), minGap: c.MinimumGap, maxGap: c.MaximumGap,
		enableDownPayment: ptrBool(c.EnableDownPayment), downPaymentPct: c.DisbursedAmountPercentageForDownPayment,
	}
	if c.OverAppliedCalculationType != nil {
		m.overAppliedType = strings.TrimSpace(*c.OverAppliedCalculationType)
	}
	m.overAppliedNumber = c.OverAppliedNumber
	if existing != nil {
		if m.principal == nil {
			m.principal = &existing.Principal
		}
		if m.minPrincipal == nil {
			m.minPrincipal = existing.MinPrincipal
		}
		if m.maxPrincipal == nil {
			m.maxPrincipal = existing.MaxPrincipal
		}
		if m.numberOfRepayments == nil {
			m.numberOfRepayments = &existing.NumberOfRepayments
		}
		if m.minNumber == nil {
			m.minNumber = existing.MinNumberRepayments
		}
		if m.maxNumber == nil {
			m.maxNumber = existing.MaxNumberRepayments
		}
		if m.interestRate == nil {
			m.interestRate = &existing.InterestRatePerPeriod
		}
		if m.minInterestRate == nil {
			m.minInterestRate = existing.MinInterestRatePerPeriod
		}
		if m.maxInterestRate == nil {
			m.maxInterestRate = existing.MaxInterestRatePerPeriod
		}
		if c.MultiDisburseLoan == nil {
			m.multiDisburse = existing.MultiDisburseLoan
		}
		if c.DisallowExpectedDisbursements == nil {
			m.disallowExpected = existing.DisallowExpectedDisbursements
		}
		if c.AllowApprovedDisbursedAmountsOverApplied == nil {
			m.allowOverApplied = existing.AllowApprovedDisbursedAmountsOverApplied
		}
		if c.OverAppliedCalculationType == nil && existing.OverAppliedCalculationType != nil {
			m.overAppliedType = *existing.OverAppliedCalculationType
		}
		if m.overAppliedNumber == nil {
			m.overAppliedNumber = existing.OverAppliedNumber
		}
		if c.HoldGuaranteeFunds == nil {
			m.holdGuaranteeFunds = existing.HoldGuaranteeFunds
		}
		if m.mandatoryGuarantee == nil {
			m.mandatoryGuarantee = existing.MandatoryGuarantee
		}
		if m.minOwnFunds == nil {
			m.minOwnFunds = existing.MinimumGuaranteeFromOwnFunds
		}
		if m.minGuarantor == nil {
			m.minGuarantor = existing.MinimumGuaranteeFromGuarantor
		}
		if c.AllowVariableInstallments == nil {
			m.allowVariable = existing.AllowVariableInstallments
		}
		if m.minGap == nil {
			m.minGap = existing.MinimumGap
		}
		if m.maxGap == nil {
			m.maxGap = existing.MaximumGap
		}
		if c.EnableDownPayment == nil {
			m.enableDownPayment = existing.EnableDownPayment
		}
		if m.downPaymentPct == nil {
			m.downPaymentPct = existing.DisbursedAmountPercentageForDownPayment
		}
	}
	if c.StartDate != nil && c.CloseDate != nil && c.CloseDate.Before(*c.StartDate) {
		m.dateBefore = true
	} else if existing != nil && c.StartDate != nil && existing.CloseDate != nil && existing.CloseDate.Before(*c.StartDate) {
		m.dateBefore = true
	} else if existing != nil && c.CloseDate != nil && existing.StartDate != nil && c.CloseDate.Before(*existing.StartDate) {
		m.dateBefore = true
	}
	return m
}

func ptrBool(v *bool) bool { return v != nil && *v }

func validateConsistency(m mergedValues) error {
	if m.dateBefore {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.product.close.date.cannot.be.before.start.date.close.date",
			DefaultUserMessage:       "Loan product close date cannot be before the start date",
		}
	}
	// Min/max term constraints.
	if m.minPrincipal != nil && m.maxPrincipal != nil && *m.minPrincipal > *m.maxPrincipal {
		return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.loanproduct.maxPrincipal.is.less.than.minPrincipal",
				"The parameter `maxPrincipal` must be greater than or equal to `minPrincipal`.", "maxPrincipal"),
		}}
	}
	if m.principal != nil && m.minPrincipal != nil && *m.principal < *m.minPrincipal {
		return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.loanproduct.principal.is.less.than.minPrincipal",
				"The parameter `principal` must be greater than or equal to `minPrincipal`.", "principal"),
		}}
	}
	if m.principal != nil && m.maxPrincipal != nil && *m.principal > *m.maxPrincipal {
		return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.loanproduct.principal.is.greater.than.maxPrincipal",
				"The parameter `principal` must be less than or equal to `maxPrincipal`.", "principal"),
		}}
	}
	if m.minNumber != nil && m.maxNumber != nil && *m.minNumber > *m.maxNumber {
		return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.loanproduct.maxNumberOfRepayments.is.less.than.minNumberOfRepayments",
				"The parameter `maxNumberOfRepayments` must be greater than or equal to `minNumberOfRepayments`.", "maxNumberOfRepayments"),
		}}
	}
	if m.minInterestRate != nil && m.maxInterestRate != nil && *m.minInterestRate > *m.maxInterestRate {
		return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.loanproduct.maxInterestRatePerPeriod.is.less.than.minInterestRatePerPeriod",
				"The parameter `maxInterestRatePerPeriod` must be greater than or equal to `minInterestRatePerPeriod`.", "maxInterestRatePerPeriod"),
		}}
	}
	if m.disallowExpected && !m.multiDisburse {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.allowMultipleDisbursals.not.set.disallowExpectedDisbursements.cant.be.set",
			DefaultUserMessage:       "Allow Multiple Disbursals Not Set - Disallow Expected Disbursals Can't Be Set",
		}
	}
	if m.overAppliedType == "" {
		if m.allowOverApplied {
			return &core.PlatformDomainRuleException{
				GlobalisationMessageCode: "error.msg.allowApprovedDisbursedAmountsOverApplied.is.set.overAppliedCalculationType.is.mandatory",
				DefaultUserMessage:       "Allow Approved / Disbursed Amounts Over Applied is Set - Over Applied Calculation Type is Mandatory",
			}
		}
	} else {
		if !m.allowOverApplied {
			return &core.PlatformDomainRuleException{
				GlobalisationMessageCode: "error.msg.allowApprovedDisbursedAmountsOverApplied.is.not.set.overAppliedCalculationType.cant.be.entered",
				DefaultUserMessage:       "Allow Approved / Disbursed Amounts Over Applied is Not Set - Over Applied Calculation Type Can't Be Entered",
			}
		}
		if m.overAppliedType != "percentage" && m.overAppliedType != "flat" {
			return &core.PlatformDomainRuleException{
				GlobalisationMessageCode: "error.msg.overAppliedCalculationType.must.be.percentage.or.flat",
				DefaultUserMessage:       "Over Applied Calculation Type Must Be 'percentage' or 'flat'",
			}
		}
	}
	if m.overAppliedNumber != nil {
		if !m.allowOverApplied {
			return &core.PlatformDomainRuleException{
				GlobalisationMessageCode: "error.msg.allowApprovedDisbursedAmountsOverApplied.is.not.set.overAppliedNumber.cant.be.entered",
				DefaultUserMessage:       "Allow Approved / Disbursed Amounts Over Applied is Not Set - Over Applied Number Can't Be Entered",
			}
		}
	} else if m.allowOverApplied {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.allowApprovedDisbursedAmountsOverApplied.is.set.overAppliedNumber.is.mandatory",
			DefaultUserMessage:       "Allow Approved / Disbursed Amounts Over Applied is Set - Over Applied Number is Mandatory",
		}
	}
	if m.holdGuaranteeFunds && m.mandatoryGuarantee == nil {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loanproduct.mandatory.guarantee.required",
			DefaultUserMessage:       "Mandatory guarantee is required when hold guarantee funds is enabled",
		}
	}
	if m.allowVariable && m.minGap != nil && m.maxGap != nil && *m.minGap > *m.maxGap {
		return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.loanproduct.maximumGap.is.less.than.minimumGap",
				"The parameter `maximumGap` must be greater than or equal to `minimumGap`.", "maximumGap"),
		}}
	}
	if m.enableDownPayment && m.downPaymentPct == nil {
		return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.loanproduct.disbursedAmountPercentageForDownPayment.cannot.be.blank",
				"The parameter `disbursedAmountPercentageForDownPayment` is mandatory.", "disbursedAmountPercentageForDownPayment"),
		}}
	}
	return nil
}
