package serialization

import (
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	loanproductdomain "github.com/jbkolaka/fineract-go/loan/pkg/portfolio/loanproduct/domain"
)

func newBuilder(resource string) *core.DataValidatorBuilder {
	return core.NewDataValidatorBuilder(nil).Resource(resource)
}

func positiveAmount(b *core.DataValidatorBuilder, resource, name string, v *float64, ignoreNull bool) *core.DataValidatorBuilder {
	if v == nil {
		if !ignoreNull {
			b = b.Reset()
			b.Parameter(name).Value(nil).NotNull()
		}
		return b
	}
	if *v <= 0 {
		b = b.Reset()
		b.Parameter(name).Value(*v).FailWithExactCodeAndMessage(
			"validation.msg."+resource+"."+name+".not.greater.than.zero",
			"The parameter `"+name+"` must be greater than 0.", *v, 0)
	}
	return b
}

func positiveInteger(b *core.DataValidatorBuilder, resource, name string, v *int, ignoreNull bool) *core.DataValidatorBuilder {
	if v == nil {
		if !ignoreNull {
			b = b.Reset()
			b.Parameter(name).Value(nil).NotNull()
		}
		return b
	}
	if *v <= 0 {
		b = b.Reset()
		b.Parameter(name).Value(*v).FailWithExactCodeAndMessage(
			"validation.msg."+resource+"."+name+".not.greater.than.zero",
			"The parameter `"+name+"` must be greater than 0.", *v, 0)
	}
	return b
}

func zeroOrPositiveInteger(b *core.DataValidatorBuilder, resource, name string, v *int) *core.DataValidatorBuilder {
	if v != nil && *v < 0 {
		b = b.Reset()
		b.Parameter(name).Value(*v).FailWithExactCodeAndMessage(
			"validation.msg."+resource+"."+name+".not.zero.or.greater",
			"The parameter `"+name+"` must be zero or greater.", *v, 0)
	}
	return b
}

func zeroOrPositiveAmount(b *core.DataValidatorBuilder, resource, name string, v *float64) *core.DataValidatorBuilder {
	if v != nil && *v < 0 {
		b = b.Reset()
		b.Parameter(name).Value(*v).FailWithExactCodeAndMessage(
			"validation.msg."+resource+"."+name+".not.zero.or.greater",
			"The parameter `"+name+"` must be greater than or equal to 0.", *v, 0)
	}
	return b
}

func supportedFrequency(v int) bool {
	switch v {
	case 0, 1, 2, 3, 6:
		return true
	default:
		return false
	}
}

// ValidateLoanApplication mirrors LoanApplicationValidator for the supported field subset.
func ValidateLoanApplication(c LoanApplicationCommand, update bool) error {
	required := !update
	b := newBuilder("loan")

	if required || c.LoanType != nil {
		b = b.Reset()
		b.Parameter("loanType").Value(c.LoanType).NotNull().InMinMaxRange(1, 5)
	}
	loanType := c.LoanType
	if loanType != nil {
		switch *loanType {
		case 1:
			if required || c.ClientID != nil {
				b = b.Reset()
				b.Parameter("clientId").Value(c.ClientID).NotNull().LongGreaterThanZero()
			}
			if c.GroupID != nil && *c.GroupID <= 0 {
				b = b.Reset()
				b.Parameter("groupId").Value(*c.GroupID).LongGreaterThanZero()
			}
		case 2:
			if required || c.GroupID != nil {
				b = b.Reset()
				b.Parameter("groupId").Value(c.GroupID).NotNull().LongGreaterThanZero()
			}
			if c.ClientID != nil && *c.ClientID <= 0 {
				b = b.Reset()
				b.Parameter("clientId").Value(*c.ClientID).LongGreaterThanZero()
			}
		default:
			if required && (c.ClientID == nil && c.GroupID == nil) {
				b = b.Reset()
				b.Parameter("clientId").Value(nil).NotNull()
			} else if c.ClientID != nil && *c.ClientID <= 0 {
				b = b.Reset()
				b.Parameter("clientId").Value(*c.ClientID).LongGreaterThanZero()
			} else if c.GroupID != nil && *c.GroupID <= 0 {
				b = b.Reset()
				b.Parameter("groupId").Value(*c.GroupID).LongGreaterThanZero()
			}
		}
	}
	if required || c.ProductID != nil {
		b = b.Reset()
		b.Parameter("productId").Value(c.ProductID).NotNull().LongGreaterThanZero()
	}
	if c.AccountNo != nil {
		b = b.Reset()
		b.Parameter("accountNo").Value(c.AccountNo).IgnoreIfNull().NotBlank().NotExceedingLengthOf(20)
	}
	if c.ExternalID != nil {
		b = b.Reset()
		b.Parameter("externalId").Value(c.ExternalID).IgnoreIfNull().NotExceedingLengthOf(100)
	}
	if required || c.Principal != nil {
		b = positiveAmount(b, "loan", "principal", c.Principal, false)
	}
	if required || c.LoanTermFrequency != nil {
		b = positiveInteger(b, "loan", "loanTermFrequency", c.LoanTermFrequency, false)
	}
	if required || c.LoanTermFrequencyType != nil {
		b = b.Reset()
		b.Parameter("loanTermFrequencyType").Value(c.LoanTermFrequencyType).NotNull()
		if c.LoanTermFrequencyType != nil && !supportedFrequency(*c.LoanTermFrequencyType) {
			b = b.Reset()
			b.Parameter("loanTermFrequencyType").Value(*c.LoanTermFrequencyType).FailWithCode("not.supported")
		}
	}
	if required || c.NumberOfRepayments != nil {
		b = positiveInteger(b, "loan", "numberOfRepayments", c.NumberOfRepayments, false)
	}
	if required || c.RepaymentEvery != nil {
		b = positiveInteger(b, "loan", "repaymentEvery", c.RepaymentEvery, false)
	}
	if required || c.RepaymentFrequencyType != nil {
		b = b.Reset()
		b.Parameter("repaymentFrequencyType").Value(c.RepaymentFrequencyType).NotNull()
		if c.RepaymentFrequencyType != nil && !supportedFrequency(*c.RepaymentFrequencyType) {
			b = b.Reset()
			b.Parameter("repaymentFrequencyType").Value(*c.RepaymentFrequencyType).FailWithCode("not.supported")
		}
	}
	if c.FixedLength != nil {
		b = positiveInteger(b, "loan", "fixedLength", c.FixedLength, true)
	}
	if c.FirstRepaymentDayOfMonth != nil || c.SecondRepaymentDayOfMonth != nil {
		first, second := c.FirstRepaymentDayOfMonth, c.SecondRepaymentDayOfMonth
		b = b.Reset()
		b.Parameter("firstRepaymentDayOfMonth").Value(first).NotNull().InMinMaxRange(1, 27)
		b = b.Reset()
		b.Parameter("secondRepaymentDayOfMonth").Value(second).NotNull().InMinMaxRange(2, 31)
		if first != nil && second != nil && *second <= *first {
			b = b.Reset()
			b.Parameter("secondRepaymentDayOfMonth").Value(*second).FailWithCode("must.be.greater.than.first.repayment.day.of.month")
		}
		freq := 2
		if c.RepaymentFrequencyType != nil {
			freq = *c.RepaymentFrequencyType
		}
		if freq != 6 {
			param := "firstRepaymentDayOfMonth"
			if first == nil {
				param = "secondRepaymentDayOfMonth"
			}
			b = b.Reset()
			b.Parameter(param).Value(first).FailWithCode("supported.only.for.semi.monthly.repayment.frequency")
		}
	} else if c.RepaymentFrequencyType != nil && *c.RepaymentFrequencyType == 6 && required {
		b = b.Reset()
		b.Parameter("firstRepaymentDayOfMonth").Value(nil).NotNull()
		b = b.Reset()
		b.Parameter("secondRepaymentDayOfMonth").Value(nil).NotNull()
	}
	if c.RepaymentFrequencyType != nil && *c.RepaymentFrequencyType == 6 && c.RepaymentEvery != nil && *c.RepaymentEvery != 1 {
		b = b.Reset()
		b.Parameter("repaymentEvery").Value(*c.RepaymentEvery).FailWithCode("must.be.one.for.semi.monthly.repayment.frequency")
	}
	if required || c.InterestRatePerPeriod != nil {
		b = positiveAmount(b, "loan", "interestRatePerPeriod", c.InterestRatePerPeriod, false)
	}
	if c.InterestRateFrequencyType != nil {
		b = b.Reset()
		b.Parameter("interestRateFrequencyType").Value(*c.InterestRateFrequencyType).InMinMaxRange(2, 4)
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
	b = zeroOrPositiveAmount(b, "loan", "inArrearsTolerance", c.InArrearsTolerance)
	if required || c.TransactionProcessingStrategyCode != nil {
		b = b.Reset()
		b.Parameter("transactionProcessingStrategyCode").Value(c.TransactionProcessingStrategyCode).NotBlank()
		if c.TransactionProcessingStrategyCode != nil && strings.TrimSpace(*c.TransactionProcessingStrategyCode) != "" {
			code := strings.TrimSpace(*c.TransactionProcessingStrategyCode)
			if _, ok := loanproductdomain.FindStrategy(code); !ok {
				return &core.ResourceNotFoundException{
					GlobalisationMessageCode: "error.msg.transactions.processing.strategy.code.invalid",
					DefaultUserMessage:       "Loan transaction processing strategy with code " + code + " does not exist",
					Args:                     []any{code},
				}
			}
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
	} {
		b = zeroOrPositiveInteger(b, "loan", g.name, g.val)
	}
	if required || c.ExpectedDisbursementDate != nil {
		b = b.Reset()
		b.Parameter("expectedDisbursementDate").Value(c.ExpectedDisbursementDate).NotNull()
	}
	if required || c.SubmittedOnDate != nil {
		b = b.Reset()
		b.Parameter("submittedOnDate").Value(c.SubmittedOnDate).NotNull()
	}
	if c.LoanOfficerID != nil && *c.LoanOfficerID <= 0 {
		b = b.Reset()
		b.Parameter("loanOfficerId").Value(*c.LoanOfficerID).LongGreaterThanZero()
	}
	if c.LoanPurposeID != nil && *c.LoanPurposeID <= 0 {
		b = b.Reset()
		b.Parameter("loanPurposeId").Value(*c.LoanPurposeID).LongGreaterThanZero()
	}
	if c.FundID != nil && *c.FundID <= 0 {
		b = b.Reset()
		b.Parameter("fundId").Value(*c.FundID).LongGreaterThanZero()
	}
	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}
	return nil
}

func ValidateLoanApproval(c LoanApprovalCommand) error {
	b := newBuilder("loanapplication")
	b = b.Reset()
	b.Parameter("approvedOnDate").Value(c.ApprovedOnDate).NotNull()
	b = positiveAmount(b, "loanapplication", "approvedLoanAmount", c.ApprovedLoanAmount, true)
	b = positiveAmount(b, "loanapplication", "netDisbursalAmount", c.NetDisbursalAmount, true)
	if c.Note != nil {
		b = b.Reset()
		b.Parameter("note").Value(c.Note).IgnoreIfNull().NotExceedingLengthOf(1000)
	}
	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}
	return nil
}

func ValidateLoanRejection(c LoanRejectionCommand) error {
	b := newBuilder("loanapplication")
	b = b.Reset()
	b.Parameter("rejectedOnDate").Value(c.RejectedOnDate).NotNull()
	if c.Note != nil {
		b = b.Reset()
		b.Parameter("note").Value(c.Note).IgnoreIfNull().NotExceedingLengthOf(1000)
	}
	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}
	return nil
}

func ValidateLoanWithdrawal(c LoanWithdrawalCommand) error {
	b := newBuilder("loanapplication")
	b = b.Reset()
	b.Parameter("withdrawnOnDate").Value(c.WithdrawnOnDate).NotNull()
	if c.Note != nil {
		b = b.Reset()
		b.Parameter("note").Value(c.Note).IgnoreIfNull().NotExceedingLengthOf(1000)
	}
	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}
	return nil
}

func ValidateLoanDisbursement(c LoanDisbursementCommand) error {
	b := newBuilder("loan.disbursement")
	b = b.Reset()
	b.Parameter("actualDisbursementDate").Value(c.ActualDisbursementDate).NotNull()
	b = positiveAmount(b, "loan.disbursement", "transactionAmount", c.TransactionAmount, true)
	b = positiveAmount(b, "loan.disbursement", "netDisbursalAmount", c.NetDisbursalAmount, true)
	if c.Note != nil {
		b = b.Reset()
		b.Parameter("note").Value(c.Note).IgnoreIfNull().NotExceedingLengthOf(1000)
	}
	if c.ExternalID != nil {
		b = b.Reset()
		b.Parameter("externalId").Value(c.ExternalID).IgnoreIfNull().NotExceedingLengthOf(100)
	}
	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}
	return nil
}

func ValidateLoanRepayment(c LoanRepaymentCommand) error {
	b := newBuilder("loan")
	b = b.Reset()
	b.Parameter("transactionDate").Value(c.TransactionDate).NotNull()
	if c.TransactionAmount == nil {
		b = b.Reset()
		b.Parameter("transactionAmount").Value(nil).NotNull()
	} else {
		b = positiveAmount(b, "loan", "transactionAmount", c.TransactionAmount, false)
	}
	if c.PaymentTypeID != nil && *c.PaymentTypeID <= 0 {
		b = b.Reset()
		b.Parameter("paymentTypeId").Value(*c.PaymentTypeID).LongGreaterThanZero()
	}
	if c.Note != nil {
		b = b.Reset()
		b.Parameter("note").Value(c.Note).IgnoreIfNull().NotExceedingLengthOf(1000)
	}
	if c.ExternalID != nil {
		b = b.Reset()
		b.Parameter("externalId").Value(c.ExternalID).IgnoreIfNull().NotExceedingLengthOf(100)
	}
	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}
	return nil
}
