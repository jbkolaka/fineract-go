package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jackc/pgx/v5"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanproduct/data"
	"github.com/jbkolaka/fineract-go/loan/pkg/portfolio/loanproduct/domain"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanproduct/serialization"
	"github.com/jbkolaka/fineract-go/loan/internal/store/postgres"
)

type LoanProductService struct {
	store     *postgres.Store
	validator *serialization.LoanProductDataValidator
}

func NewLoanProductService(store *postgres.Store) *LoanProductService {
	return &LoanProductService{store: store, validator: serialization.NewLoanProductDataValidator()}
}

func (s *LoanProductService) CreateLoanProduct(ctx context.Context, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	c, err := serialization.ParseLoanProductCommand(cmd)
	if err != nil {
		return nil, err
	}
	if err := s.validator.ValidateForCreate(c); err != nil {
		return nil, err
	}
	if err := s.validateReferences(ctx, c); err != nil {
		return nil, err
	}
	p := &domain.LoanProduct{RepaymentStartDateType: domain.RepaymentStartDisbursementDate}
	changes := map[string]any(nil)
	applyCommand(p, c, changes)
	if c.PrincipalThresholdForLastInstallment == nil {
		if p.MultiDisburseLoan {
			p.PrincipalThresholdForLastInstallment = 50
		}
	}
	p.AnnualInterestRate = domain.AnnualInterestRate(p.InterestRatePerPeriod, p.InterestRateFrequencyType)
	if err := s.checkDuplicates(ctx, p, 0); err != nil {
		return nil, err
	}
	id, err := s.store.Query.CreateLoanProduct(ctx, toCreateParams(p, userID))
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, s.duplicateError(ctx, p, 0, err)
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: core.Int64Ptr(id)}, nil
}

func (s *LoanProductService) UpdateLoanProduct(ctx context.Context, id int64, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	p, err := s.findByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.update(ctx, p, cmd, userID)
}

func (s *LoanProductService) UpdateLoanProductByExternalID(ctx context.Context, externalID string, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	p, err := s.findByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}
	return s.update(ctx, p, cmd, userID)
}

func (s *LoanProductService) update(ctx context.Context, p *domain.LoanProduct, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	c, err := serialization.ParseLoanProductCommand(cmd)
	if err != nil {
		return nil, err
	}
	if err := s.validator.ValidateForUpdate(c, p); err != nil {
		return nil, err
	}
	if err := s.validateReferences(ctx, c); err != nil {
		return nil, err
	}
	changes := map[string]any{}
	applyCommand(p, c, changes)
	p.AnnualInterestRate = domain.AnnualInterestRate(p.InterestRatePerPeriod, p.InterestRateFrequencyType)
	if err := s.checkDuplicates(ctx, p, p.ID); err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		return &core.CommandProcessingResult{ResourceID: core.Int64Ptr(p.ID)}, nil
	}
	_, err = s.store.Query.UpdateLoanProduct(ctx, toUpdateParams(p, userID))
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, s.duplicateError(ctx, p, p.ID, err)
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: core.Int64Ptr(p.ID), Changes: changes}, nil
}

func (s *LoanProductService) RetrieveAllLoanProducts(ctx context.Context) ([]data.LoanProductData, error) {
	rows, err := s.store.Query.ListLoanProducts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]data.LoanProductData, 0, len(rows))
	for _, row := range rows {
		p := rowToDomain(row)
		d, err := s.toData(ctx, p)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *LoanProductService) RetrieveLoanProductByID(ctx context.Context, id int64) (*data.LoanProductData, error) {
	p, err := s.findByID(ctx, id)
	if err != nil {
		return nil, err
	}
	d, err := s.toData(ctx, p)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *LoanProductService) RetrieveLoanProductByExternalID(ctx context.Context, externalID string) (*data.LoanProductData, error) {
	p, err := s.findByExternalID(ctx, externalID)
	if err != nil {
		return nil, err
	}
	d, err := s.toData(ctx, p)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *LoanProductService) RetrieveTemplate(ctx context.Context) (*data.LoanProductTemplateData, error) {
	return s.template(ctx)
}

func (s *LoanProductService) RetrieveLoanProductWithTemplate(ctx context.Context, id int64) (*data.LoanProductWithTemplate, error) {
	p, err := s.findByID(ctx, id)
	if err != nil {
		return nil, err
	}
	d, err := s.toData(ctx, p)
	if err != nil {
		return nil, err
	}
	t, err := s.template(ctx)
	if err != nil {
		return nil, err
	}
	return &data.LoanProductWithTemplate{LoanProductData: d, LoanProductTemplateData: *t}, nil
}

func (s *LoanProductService) template(ctx context.Context) (*data.LoanProductTemplateData, error) {
	funds, err := s.store.Query.ListFunds(ctx)
	if err != nil {
		return nil, err
	}
	currencies, err := s.store.Query.ListCurrencies(ctx)
	if err != nil {
		return nil, err
	}
	out := &data.LoanProductTemplateData{
		RepaymentFrequencyTypeOptions:        domain.RepaymentFrequencyOptions(),
		InterestRateFrequencyTypeOptions:     domain.InterestRateFrequencyOptions(),
		AmortizationTypeOptions:              domain.AmortizationOptions(),
		InterestTypeOptions:                  domain.InterestTypeOptions(),
		InterestCalculationPeriodTypeOptions: domain.InterestCalculationPeriodOptions(),
		TransactionProcessingStrategyOptions: domain.TransactionProcessingStrategies,
		AccountingRuleOptions:                domain.AccountingRuleOptions(),
		ValueConditionTypeOptions:            domain.ValueConditionOptions(),
		DaysInMonthTypeOptions:               domain.DaysInMonthOptions(),
		DaysInYearTypeOptions:                domain.DaysInYearOptions(),
		RepaymentStartDateTypeOptions:        domain.RepaymentStartDateOptions(),
	}
	for _, f := range funds {
		out.FundOptions = append(out.FundOptions, data.FundData{ID: f.ID, Name: postgres.StringValue(f.Name)})
	}
	for _, c := range currencies {
		out.CurrencyOptions = append(out.CurrencyOptions, currencyData(c))
	}
	return out, nil
}

func (s *LoanProductService) findByID(ctx context.Context, id int64) (*domain.LoanProduct, error) {
	row, err := s.store.Query.GetLoanProductByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &core.ResourceNotFoundException{
			GlobalisationMessageCode: "error.msg.loanproduct.id.invalid",
			DefaultUserMessage:       fmt.Sprintf("Loan product with identifier %d does not exist", id),
			Args:                     []any{id},
		}
	}
	if err != nil {
		return nil, err
	}
	return rowToDomain(row), nil
}

func (s *LoanProductService) findByExternalID(ctx context.Context, externalID string) (*domain.LoanProduct, error) {
	row, err := s.store.Query.GetLoanProductByExternalID(ctx, postgres.TextPtr(&externalID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, &core.ResourceNotFoundException{
			GlobalisationMessageCode: "error.msg.loanproduct.id.invalid",
			DefaultUserMessage:       fmt.Sprintf("Loan product with identifier %s does not exist", externalID),
			Args:                     []any{externalID},
		}
	}
	if err != nil {
		return nil, err
	}
	return rowToDomain(row), nil
}

func (s *LoanProductService) validateReferences(ctx context.Context, c serialization.LoanProductCommand) error {
	if c.FundID != nil {
		if _, err := s.store.Query.GetFundByID(ctx, *c.FundID); errors.Is(err, pgx.ErrNoRows) {
			return &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.fund.id.invalid",
				DefaultUserMessage:       fmt.Sprintf("Fund with identifier %d does not exist", *c.FundID),
				Args:                     []any{*c.FundID},
			}
		} else if err != nil {
			return err
		}
	}
	if c.CurrencyCode != nil {
		code := strings.TrimSpace(*c.CurrencyCode)
		if _, err := s.store.Query.GetCurrencyByCode(ctx, code); errors.Is(err, pgx.ErrNoRows) {
			return &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.currency.currencyCode.invalid",
				DefaultUserMessage:       fmt.Sprintf("Currency with code %s does not exist", code),
				Args:                     []any{code},
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func (s *LoanProductService) checkDuplicates(ctx context.Context, p *domain.LoanProduct, excludeID int64) error {
	exclude := &excludeID
	if n, err := s.store.Query.CountLoanProductsByName(ctx, postgres.CountLoanProductsByNameParams{Name: p.Name, ExcludeID: *exclude}); err != nil {
		return err
	} else if n > 0 {
		return &core.PlatformDataIntegrityException{
			GlobalisationMessageCode: "error.msg.product.loan.duplicate.name",
			DefaultUserMessage:       fmt.Sprintf("Loan product with name `%s` already exists", p.Name),
			ParameterName:            "name",
			Args:                     []any{p.Name},
		}
	}
	if n, err := s.store.Query.CountLoanProductsByShortName(ctx, postgres.CountLoanProductsByShortNameParams{ShortName: p.ShortName, ExcludeID: *exclude}); err != nil {
		return err
	} else if n > 0 {
		return &core.PlatformDataIntegrityException{
			GlobalisationMessageCode: "error.msg.product.loan.duplicate.short.name",
			DefaultUserMessage:       fmt.Sprintf("Loan product with short name `%s` already exists", p.ShortName),
			ParameterName:            "shortName",
			Args:                     []any{p.ShortName},
		}
	}
	if p.ExternalID != nil {
		if n, err := s.store.Query.CountLoanProductsByExternalID(ctx, postgres.CountLoanProductsByExternalIDParams{ExternalID: postgres.TextPtr(p.ExternalID), ExcludeID: *exclude}); err != nil {
			return err
		} else if n > 0 {
			return &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.product.loan.duplicate.externalId",
				DefaultUserMessage:       fmt.Sprintf("Loan Product with externalId `%s` already exists", *p.ExternalID),
				ParameterName:            "externalId",
				Args:                     []any{*p.ExternalID},
			}
		}
	}
	return nil
}

func (s *LoanProductService) duplicateError(ctx context.Context, p *domain.LoanProduct, excludeID int64, _ error) error {
	return &core.PlatformDataIntegrityException{
		GlobalisationMessageCode: "error.msg.product.loan.duplicate.name",
		DefaultUserMessage:       fmt.Sprintf("Loan product with name `%s` already exists", p.Name),
		ParameterName:            "name",
		Args:                     []any{p.Name},
	}
}

func (s *LoanProductService) toData(ctx context.Context, p *domain.LoanProduct) (data.LoanProductData, error) {
	var currency *data.CurrencyData
	if row, err := s.store.Query.GetCurrencyByCode(ctx, p.CurrencyCode); err == nil {
		c := currencyData(row)
		c.DecimalPlaces = p.DigitsAfterDecimal
		c.InMultiplesOf = p.InMultiplesOf
		currency = &c
	}
	fundName := ""
	if p.FundID != nil {
		if f, err := s.store.Query.GetFundByID(ctx, *p.FundID); err == nil {
			fundName = postgres.StringValue(f.Name)
		}
	}
	return data.ToData(p, currency, fundName), nil
}

func currencyData(c postgres.MCurrency) data.CurrencyData {
	return data.CurrencyData{
		Code: c.Code, Name: c.Name, DecimalPlaces: int(c.DecimalPlaces),
		InMultiplesOf: postgres.Int16Value(c.CurrencyMultiplesof),
		DisplaySymbol: postgres.StringValue(c.DisplaySymbol), NameCode: c.InternationalizedNameCode,
	}
}

// ---- command application ----

func copyString(v *string) *string     { x := *v; return &x }
func copyFloat(v *float64) *float64    { x := *v; return &x }
func copyInt(v *int) *int              { x := *v; return &x }
func copyInt64(v *int64) *int64        { x := *v; return &x }
func copyTime(v *time.Time) *time.Time { x := *v; return &x }

func setString(changes map[string]any, name string, dst *string, src *string, trim bool) {
	if src == nil {
		return
	}
	v := *src
	if trim {
		v = strings.TrimSpace(v)
	}
	if changes == nil || *dst != v {
		if changes != nil {
			changes[name] = v
		}
		*dst = v
	}
}

func setStringPtr(changes map[string]any, name string, dst **string, src *string, trim bool) {
	if src == nil {
		return
	}
	v := *src
	if trim {
		v = strings.TrimSpace(v)
	}
	if changes == nil || *dst == nil || **dst != v {
		if changes != nil {
			changes[name] = v
		}
		*dst = copyString(&v)
	}
}

func setDescription(changes map[string]any, dst **string, src *string) {
	if src == nil {
		return
	}
	v := strings.TrimSpace(*src)
	if v == "" {
		if changes != nil && *dst != nil {
			changes["description"] = nil
		}
		*dst = nil
		return
	}
	if changes == nil || *dst == nil || **dst != v {
		if changes != nil {
			changes["description"] = v
		}
		*dst = copyString(&v)
	}
}

func setFloat(changes map[string]any, name string, dst *float64, src *float64) {
	if src == nil {
		return
	}
	if changes == nil || *dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = *src
	}
}

func setFloatPtr(changes map[string]any, name string, dst **float64, src *float64) {
	if src == nil {
		return
	}
	if changes == nil || *dst == nil || **dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = copyFloat(src)
	}
}

func setInt(changes map[string]any, name string, dst *int, src *int) {
	if src == nil {
		return
	}
	if changes == nil || *dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = *src
	}
}

func setIntPtr(changes map[string]any, name string, dst **int, src *int) {
	if src == nil {
		return
	}
	if changes == nil || *dst == nil || **dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = copyInt(src)
	}
}

func setInt64Ptr(changes map[string]any, name string, dst **int64, src *int64) {
	if src == nil {
		return
	}
	if changes == nil || *dst == nil || **dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = copyInt64(src)
	}
}

func setBool(changes map[string]any, name string, dst *bool, src *bool) {
	if src == nil {
		return
	}
	if changes == nil || *dst != *src {
		if changes != nil {
			changes[name] = *src
		}
		*dst = *src
	}
}

func setDate(changes map[string]any, name string, dst **time.Time, src *time.Time) {
	if src == nil {
		return
	}
	if changes == nil || *dst == nil || !(*dst).Equal(*src) {
		if changes != nil {
			changes[name] = src.Format("2006-01-02")
		}
		*dst = copyTime(src)
	}
}

func applyCommand(p *domain.LoanProduct, c serialization.LoanProductCommand, changes map[string]any) {
	setString(changes, "name", &p.Name, c.Name, true)
	setString(changes, "shortName", &p.ShortName, c.ShortName, true)
	setDescription(changes, &p.Description, c.Description)
	setStringPtr(changes, "externalId", &p.ExternalID, c.ExternalID, true)
	setInt64Ptr(changes, "fundId", &p.FundID, c.FundID)
	setBool(changes, "includeInBorrowerCycle", &p.IncludeInBorrowerCycle, c.IncludeInBorrowerCycle)
	setBool(changes, "useBorrowerCycle", &p.UseBorrowerCycle, c.UseBorrowerCycle)
	setDate(changes, "startDate", &p.StartDate, c.StartDate)
	setDate(changes, "closeDate", &p.CloseDate, c.CloseDate)

	setString(changes, "currencyCode", &p.CurrencyCode, c.CurrencyCode, true)
	if c.DigitsAfterDecimal != nil {
		setInt(changes, "digitsAfterDecimal", &p.DigitsAfterDecimal, c.DigitsAfterDecimal)
	}
	setIntPtr(changes, "inMultiplesOf", &p.InMultiplesOf, c.InMultiplesOf)
	setFloat(changes, "principal", &p.Principal, c.Principal)
	setFloatPtr(changes, "minPrincipal", &p.MinPrincipal, c.MinPrincipal)
	setFloatPtr(changes, "maxPrincipal", &p.MaxPrincipal, c.MaxPrincipal)
	if c.NumberOfRepayments != nil {
		setInt(changes, "numberOfRepayments", &p.NumberOfRepayments, c.NumberOfRepayments)
	}
	setIntPtr(changes, "minNumberOfRepayments", &p.MinNumberRepayments, c.MinNumberRepayments)
	setIntPtr(changes, "maxNumberOfRepayments", &p.MaxNumberRepayments, c.MaxNumberRepayments)
	if c.RepaymentEvery != nil {
		setInt(changes, "repaymentEvery", &p.RepaymentEvery, c.RepaymentEvery)
	}
	if c.RepaymentFrequencyType != nil {
		setInt(changes, "repaymentFrequencyType", &p.RepaymentFrequencyType, c.RepaymentFrequencyType)
	}
	setIntPtr(changes, "firstRepaymentDayOfMonth", &p.FirstRepaymentDayOfMonth, c.FirstRepaymentDayOfMonth)
	setIntPtr(changes, "secondRepaymentDayOfMonth", &p.SecondRepaymentDayOfMonth, c.SecondRepaymentDayOfMonth)
	setIntPtr(changes, "fixedLength", &p.FixedLength, c.FixedLength)
	setFloat(changes, "interestRatePerPeriod", &p.InterestRatePerPeriod, c.InterestRatePerPeriod)
	setFloatPtr(changes, "minInterestRatePerPeriod", &p.MinInterestRatePerPeriod, c.MinInterestRatePerPeriod)
	setFloatPtr(changes, "maxInterestRatePerPeriod", &p.MaxInterestRatePerPeriod, c.MaxInterestRatePerPeriod)
	if c.InterestRateFrequencyType != nil {
		setInt(changes, "interestRateFrequencyType", &p.InterestRateFrequencyType, c.InterestRateFrequencyType)
	}
	if c.AmortizationType != nil {
		setInt(changes, "amortizationType", &p.AmortizationType, c.AmortizationType)
	}
	if c.InterestType != nil {
		setInt(changes, "interestType", &p.InterestType, c.InterestType)
	}
	if c.InterestCalculationPeriodType != nil {
		setInt(changes, "interestCalculationPeriodType", &p.InterestCalculationPeriodType, c.InterestCalculationPeriodType)
	}
	setBool(changes, "allowPartialPeriodInterestCalculation", &p.AllowPartialPeriodInterestCalculation, c.AllowPartialPeriodInterestCalculation)
	setFloatPtr(changes, "inArrearsTolerance", &p.InArrearsTolerance, c.InArrearsTolerance)

	if c.TransactionProcessingStrategyCode != nil {
		code := strings.TrimSpace(*c.TransactionProcessingStrategyCode)
		if p.TransactionProcessingStrategyCode != code {
			p.TransactionProcessingStrategyCode = code
			if changes != nil {
				changes["transactionProcessingStrategyCode"] = code
			}
			if s, ok := domain.FindStrategy(code); ok {
				p.TransactionProcessingStrategyName = s.Name
			}
		}
	}
	setInt(changes, "graceOnPrincipalPayment", &p.GraceOnPrincipalPayment, c.GraceOnPrincipalPayment)
	setInt(changes, "recurringMoratoriumOnPrincipalPeriods", &p.RecurringMoratoriumOnPrincipalPeriods, c.RecurringMoratoriumOnPrincipalPeriods)
	setInt(changes, "graceOnInterestPayment", &p.GraceOnInterestPayment, c.GraceOnInterestPayment)
	setInt(changes, "graceOnInterestCharged", &p.GraceOnInterestCharged, c.GraceOnInterestCharged)
	setInt(changes, "graceOnArrearsAgeing", &p.GraceOnArrearsAgeing, c.GraceOnArrearsAgeing)
	setIntPtr(changes, "overdueDaysForNPA", &p.OverdueDaysForNPA, c.OverdueDaysForNPA)

	if c.DaysInMonthType != nil {
		setInt(changes, "daysInMonthType", &p.DaysInMonthType, c.DaysInMonthType)
	}
	if c.DaysInYearType != nil {
		setInt(changes, "daysInYearType", &p.DaysInYearType, c.DaysInYearType)
	}
	setBool(changes, "isInterestRecalculationEnabled", &p.IsInterestRecalculationEnabled, c.IsInterestRecalculationEnabled)
	setIntPtr(changes, "minimumDaysBetweenDisbursalAndFirstRepayment", &p.MinimumDaysBetweenDisbursalAndFirstRepayment, c.MinimumDaysBetweenDisbursalAndFirstRepayment)
	setBool(changes, "canDefineInstallmentAmount", &p.CanDefineInstallmentAmount, c.CanDefineInstallmentAmount)
	setIntPtr(changes, "installmentAmountInMultiplesOf", &p.InstallmentAmountInMultiplesOf, c.InstallmentAmountInMultiplesOf)
	if c.RepaymentStartDateType != nil {
		setInt(changes, "repaymentStartDateType", &p.RepaymentStartDateType, c.RepaymentStartDateType)
	}
	if c.AccountingRule != nil {
		setInt(changes, "accountingRule", &p.AccountingRule, c.AccountingRule)
	}

	setBool(changes, "canUseForTopup", &p.CanUseForTopup, c.CanUseForTopup)
	setFloatPtr(changes, "fixedPrincipalPercentagePerInstallment", &p.FixedPrincipalPercentagePerInstallment, c.FixedPrincipalPercentagePerInstallment)
	setFloat(changes, "principalThresholdForLastInstallment", &p.PrincipalThresholdForLastInstallment, c.PrincipalThresholdForLastInstallment)

	setBool(changes, "multiDisburseLoan", &p.MultiDisburseLoan, c.MultiDisburseLoan)
	setIntPtr(changes, "maxTrancheCount", &p.MaxTrancheCount, c.MaxTrancheCount)
	setFloatPtr(changes, "outstandingLoanBalance", &p.OutstandingLoanBalance, c.OutstandingLoanBalance)
	setBool(changes, "allowFullTermForTranche", &p.AllowFullTermForTranche, c.AllowFullTermForTranche)
	setBool(changes, "disallowExpectedDisbursements", &p.DisallowExpectedDisbursements, c.DisallowExpectedDisbursements)
	setBool(changes, "allowApprovedDisbursedAmountsOverApplied", &p.AllowApprovedDisbursedAmountsOverApplied, c.AllowApprovedDisbursedAmountsOverApplied)
	setStringPtr(changes, "overAppliedCalculationType", &p.OverAppliedCalculationType, c.OverAppliedCalculationType, true)
	setIntPtr(changes, "overAppliedNumber", &p.OverAppliedNumber, c.OverAppliedNumber)

	setBool(changes, "holdGuaranteeFunds", &p.HoldGuaranteeFunds, c.HoldGuaranteeFunds)
	setFloatPtr(changes, "mandatoryGuarantee", &p.MandatoryGuarantee, c.MandatoryGuarantee)
	setFloatPtr(changes, "minimumGuaranteeFromOwnFunds", &p.MinimumGuaranteeFromOwnFunds, c.MinimumGuaranteeFromOwnFunds)
	setFloatPtr(changes, "minimumGuaranteeFromGuarantor", &p.MinimumGuaranteeFromGuarantor, c.MinimumGuaranteeFromGuarantor)

	setBool(changes, "accountMovesOutOfNPAOnlyOnArrearsCompletion", &p.AccountMovesOutOfNPAOnlyOnArrearsCompletion, c.AccountMovesOutOfNPAOnlyOnArrearsCompletion)
	setBool(changes, "allowVariableInstallments", &p.AllowVariableInstallments, c.AllowVariableInstallments)
	setIntPtr(changes, "minimumGap", &p.MinimumGap, c.MinimumGap)
	setIntPtr(changes, "maximumGap", &p.MaximumGap, c.MaximumGap)

	setBool(changes, "enableDownPayment", &p.EnableDownPayment, c.EnableDownPayment)
	setFloatPtr(changes, "disbursedAmountPercentageForDownPayment", &p.DisbursedAmountPercentageForDownPayment, c.DisbursedAmountPercentageForDownPayment)
	setBool(changes, "enableAutoRepaymentForDownPayment", &p.EnableAutoRepaymentForDownPayment, c.EnableAutoRepaymentForDownPayment)
	setBool(changes, "enableAccrualActivityPosting", &p.EnableAccrualActivityPosting, c.EnableAccrualActivityPosting)
	setBool(changes, "isEqualAmortization", &p.IsEqualAmortization, c.IsEqualAmortization)

	setIntPtr(changes, "dueDaysForRepaymentEvent", &p.DueDaysForRepaymentEvent, c.DueDaysForRepaymentEvent)
	setIntPtr(changes, "overDueDaysForRepaymentEvent", &p.OverDueDaysForRepaymentEvent, c.OverDueDaysForRepaymentEvent)
	setBool(changes, "enableInstallmentLevelDelinquency", &p.EnableInstallmentLevelDelinquency, c.EnableInstallmentLevelDelinquency)

	if c.AllowAttributeOverrides != nil {
		a := &p.AllowAttributeOverrides
		setOptBool := func(name string, dst *bool, src *bool) {
			if src != nil && *dst != *src {
				*dst = *src
				if changes != nil {
					changes["allowAttributeOverrides"] = p.AllowAttributeOverrides
					_ = name
				}
			}
		}
		setOptBool("amortizationType", &a.AmortizationType, c.AllowAttributeOverrides.AmortizationType)
		setOptBool("interestType", &a.InterestType, c.AllowAttributeOverrides.InterestType)
		setOptBool("transactionProcessingStrategyCode", &a.TransactionProcessingStrategyCode, c.AllowAttributeOverrides.TransactionProcessingStrategyCode)
		setOptBool("interestCalculationPeriodType", &a.InterestCalculationPeriodType, c.AllowAttributeOverrides.InterestCalculationPeriodType)
		setOptBool("inArrearsTolerance", &a.InArrearsTolerance, c.AllowAttributeOverrides.InArrearsTolerance)
		setOptBool("repaymentEvery", &a.RepaymentEvery, c.AllowAttributeOverrides.RepaymentEvery)
		setOptBool("graceOnPrincipalAndInterestPayment", &a.GraceOnPrincipalAndInterestPayment, c.AllowAttributeOverrides.GraceOnPrincipalAndInterestPayment)
		setOptBool("graceOnArrearsAgeing", &a.GraceOnArrearsAgeing, c.AllowAttributeOverrides.GraceOnArrearsAgeing)
	}
}

// ---- database mapping ----

func rowToDomain(r postgres.MProductLoan) *domain.LoanProduct {
	p := &domain.LoanProduct{
		ID: r.ID, Name: r.Name, ShortName: r.ShortName,
		Description: postgres.StringPtr(r.Description), ExternalID: postgres.StringPtr(r.ExternalID),
		FundID:                 postgres.Int64Value(r.FundID),
		IncludeInBorrowerCycle: r.IncludeInBorrowerCycle, UseBorrowerCycle: r.UseBorrowerCycle,
		StartDate: postgres.DateValue(r.StartDate), CloseDate: postgres.DateValue(r.CloseDate),
		CurrencyCode: r.CurrencyCode, DigitsAfterDecimal: int(r.DigitsAfterDecimal),
		InMultiplesOf: postgres.Int16Value(r.InMultiplesOf),
		Principal:     postgres.NumericFloat64Value(r.PrincipalAmount), MinPrincipal: postgres.NumericFloat64(r.MinPrincipalAmount),
		MaxPrincipal:       postgres.NumericFloat64(r.MaxPrincipalAmount),
		NumberOfRepayments: int(r.NumberOfRepayments), MinNumberRepayments: postgres.Int32Value(r.MinNumberOfRepayments),
		MaxNumberRepayments: postgres.Int32Value(r.MaxNumberOfRepayments), RepaymentEvery: int(r.RepayEvery),
		RepaymentFrequencyType:    int(r.RepaymentPeriodFrequencyEnum),
		FirstRepaymentDayOfMonth:  postgres.Int16Value(r.FirstRepaymentDayOfMonth),
		SecondRepaymentDayOfMonth: postgres.Int16Value(r.SecondRepaymentDayOfMonth),
		FixedLength:               postgres.Int32Value(r.FixedLength),
		InterestRatePerPeriod:     postgres.NumericFloat64Value(r.NominalInterestRatePerPeriod),
		MinInterestRatePerPeriod:  postgres.NumericFloat64(r.MinNominalInterestRatePerPeriod),
		MaxInterestRatePerPeriod:  postgres.NumericFloat64(r.MaxNominalInterestRatePerPeriod),
		InterestRateFrequencyType: int(r.InterestPeriodFrequencyEnum),
		AnnualInterestRate:        postgres.NumericFloat64Value(r.AnnualNominalInterestRate),
		AmortizationType:          int(r.AmortizationMethodEnum), InterestType: int(r.InterestMethodEnum),
		InterestCalculationPeriodType:         int(r.InterestCalculatedInPeriodEnum),
		AllowPartialPeriodInterestCalculation: r.AllowPartialPeriodInterestCalculation,
		InArrearsTolerance:                    postgres.NumericFloat64(r.ArrearstoleranceAmount),
		TransactionProcessingStrategyCode:     r.LoanTransactionStrategyCode,
		TransactionProcessingStrategyName:     postgres.StringValue(r.LoanTransactionStrategyName),
		GraceOnPrincipalPayment:               int(r.GraceOnPrincipalPeriods),
		RecurringMoratoriumOnPrincipalPeriods: int(r.RecurringMoratoriumPrincipalPeriods),
		GraceOnInterestPayment:                int(r.GraceOnInterestPeriods), GraceOnInterestCharged: int(r.GraceInterestFreePeriods),
		GraceOnArrearsAgeing: int(r.GraceOnArrearsAgeing), OverdueDaysForNPA: postgres.Int32Value(r.OverdueDaysForNpa),
		DaysInMonthType: int(r.DaysInMonthEnum), DaysInYearType: int(r.DaysInYearEnum),
		IsInterestRecalculationEnabled:               r.InterestRecalculationEnabled,
		MinimumDaysBetweenDisbursalAndFirstRepayment: postgres.Int32Value(r.MinimumDaysBetweenDisbursalAndFirstRepayment),
		CanDefineInstallmentAmount:                   r.CanDefineFixedEmiAmount,
		InstallmentAmountInMultiplesOf:               postgres.Int32Value(r.InstallmentAmountInMultiplesOf),
		RepaymentStartDateType:                       int(r.RepaymentStartDateType), AccountingRule: int(r.AccountingType),
		CanUseForTopup:                         r.CanUseForTopup,
		FixedPrincipalPercentagePerInstallment: postgres.NumericFloat64(r.FixedPrincipalPercentagePerInstallment),
		PrincipalThresholdForLastInstallment:   postgres.NumericFloat64Value(r.PrincipalThresholdForLastInstallment),
		MultiDisburseLoan:                      r.MultiDisburseLoan, MaxTrancheCount: postgres.Int32Value(r.MaxTrancheCount),
		OutstandingLoanBalance:                      postgres.NumericFloat64(r.OutstandingLoanBalance),
		AllowFullTermForTranche:                     r.AllowFullTermForTranche,
		DisallowExpectedDisbursements:               r.DisallowExpectedDisbursements,
		AllowApprovedDisbursedAmountsOverApplied:    r.AllowApprovedDisbursedAmountsOverApplied,
		OverAppliedCalculationType:                  postgres.StringPtr(r.OverAppliedCalculationType),
		OverAppliedNumber:                           postgres.Int32Value(r.OverAppliedNumber),
		HoldGuaranteeFunds:                          r.HoldGuaranteeFunds,
		MandatoryGuarantee:                          postgres.NumericFloat64(r.MandatoryGuarantee),
		MinimumGuaranteeFromOwnFunds:                postgres.NumericFloat64(r.MinimumGuaranteeFromOwnFunds),
		MinimumGuaranteeFromGuarantor:               postgres.NumericFloat64(r.MinimumGuaranteeFromGuarantor),
		AccountMovesOutOfNPAOnlyOnArrearsCompletion: r.AccountMovesOutOfNpaOnlyOnArrearsCompletion,
		AllowVariableInstallments:                   r.AllowVariableInstallments,
		MinimumGap:                                  postgres.Int32Value(r.MinimumGap), MaximumGap: postgres.Int32Value(r.MaximumGap),
		EnableDownPayment:                       r.EnableDownPayment,
		DisbursedAmountPercentageForDownPayment: postgres.NumericFloat64(r.DisbursedAmountPercentageForDownPayment),
		EnableAutoRepaymentForDownPayment:       r.EnableAutoRepaymentForDownPayment,
		EnableAccrualActivityPosting:            r.EnableAccrualActivityPosting, IsEqualAmortization: r.IsEqualAmortization,
		DueDaysForRepaymentEvent:          postgres.Int32Value(r.DueDaysForRepaymentEvent),
		OverDueDaysForRepaymentEvent:      postgres.Int32Value(r.OverdueDaysForRepaymentEvent),
		EnableInstallmentLevelDelinquency: r.EnableInstallmentLevelDelinquency,
	}
	if len(r.AllowAttributeOverrides) > 0 {
		_ = json.Unmarshal(r.AllowAttributeOverrides, &p.AllowAttributeOverrides)
	}
	if r.CreatedOnUtc.Valid {
		p.CreatedOnUtc = r.CreatedOnUtc.Time
	}
	if r.LastModifiedOnUtc.Valid {
		p.LastModifiedOnUtc = r.LastModifiedOnUtc.Time
	}
	return p
}

func attrJSON(a domain.AttributeOverrides) []byte {
	b, _ := json.Marshal(a)
	return b
}

func toCreateParams(p *domain.LoanProduct, userID int64) postgres.CreateLoanProductParams {
	createdBy := userID
	return postgres.CreateLoanProductParams{
		Name: p.Name, ShortName: p.ShortName, Description: postgres.TextPtr(p.Description),
		ExternalID: postgres.TextPtr(p.ExternalID), FundID: postgres.Int8Ptr(p.FundID),
		IncludeInBorrowerCycle: p.IncludeInBorrowerCycle, UseBorrowerCycle: p.UseBorrowerCycle,
		StartDate: postgres.DatePtr(p.StartDate), CloseDate: postgres.DatePtr(p.CloseDate),
		CurrencyCode: p.CurrencyCode, DigitsAfterDecimal: int16(p.DigitsAfterDecimal),
		InMultiplesOf:         postgres.Int2Ptr(p.InMultiplesOf),
		PrincipalAmount:       postgres.NumericFromFloat64(p.Principal),
		MinPrincipalAmount:    postgres.NumericFromFloat64Ptr(p.MinPrincipal),
		MaxPrincipalAmount:    postgres.NumericFromFloat64Ptr(p.MaxPrincipal),
		NumberOfRepayments:    int32(p.NumberOfRepayments),
		MinNumberOfRepayments: postgres.Int4Ptr(p.MinNumberRepayments),
		MaxNumberOfRepayments: postgres.Int4Ptr(p.MaxNumberRepayments),
		RepayEvery:            int32(p.RepaymentEvery), RepaymentPeriodFrequencyEnum: int16(p.RepaymentFrequencyType),
		FirstRepaymentDayOfMonth:        postgres.Int2Ptr(p.FirstRepaymentDayOfMonth),
		SecondRepaymentDayOfMonth:       postgres.Int2Ptr(p.SecondRepaymentDayOfMonth),
		FixedLength:                     postgres.Int4Ptr(p.FixedLength),
		NominalInterestRatePerPeriod:    postgres.NumericFromFloat64(p.InterestRatePerPeriod),
		MinNominalInterestRatePerPeriod: postgres.NumericFromFloat64Ptr(p.MinInterestRatePerPeriod),
		MaxNominalInterestRatePerPeriod: postgres.NumericFromFloat64Ptr(p.MaxInterestRatePerPeriod),
		InterestPeriodFrequencyEnum:     int16(p.InterestRateFrequencyType),
		AnnualNominalInterestRate:       postgres.NumericFromFloat64(p.AnnualInterestRate),
		AmortizationMethodEnum:          int16(p.AmortizationType), InterestMethodEnum: int16(p.InterestType),
		InterestCalculatedInPeriodEnum:        int16(p.InterestCalculationPeriodType),
		AllowPartialPeriodInterestCalculation: p.AllowPartialPeriodInterestCalculation,
		ArrearstoleranceAmount:                postgres.NumericFromFloat64Ptr(p.InArrearsTolerance),
		LoanTransactionStrategyCode:           p.TransactionProcessingStrategyCode,
		LoanTransactionStrategyName:           postgres.TextPtr(&p.TransactionProcessingStrategyName),
		GraceOnPrincipalPeriods:               int32(p.GraceOnPrincipalPayment),
		RecurringMoratoriumPrincipalPeriods:   int32(p.RecurringMoratoriumOnPrincipalPeriods),
		GraceOnInterestPeriods:                int32(p.GraceOnInterestPayment),
		GraceInterestFreePeriods:              int32(p.GraceOnInterestCharged),
		GraceOnArrearsAgeing:                  int32(p.GraceOnArrearsAgeing),
		OverdueDaysForNpa:                     postgres.Int4Ptr(p.OverdueDaysForNPA),
		DaysInMonthEnum:                       int16(p.DaysInMonthType), DaysInYearEnum: int16(p.DaysInYearType),
		InterestRecalculationEnabled:                 p.IsInterestRecalculationEnabled,
		MinimumDaysBetweenDisbursalAndFirstRepayment: postgres.Int4Ptr(p.MinimumDaysBetweenDisbursalAndFirstRepayment),
		CanDefineFixedEmiAmount:                      p.CanDefineInstallmentAmount,
		InstallmentAmountInMultiplesOf:               postgres.Int4Ptr(p.InstallmentAmountInMultiplesOf),
		RepaymentStartDateType:                       int16(p.RepaymentStartDateType), AccountingType: int16(p.AccountingRule),
		CanUseForTopup:                         p.CanUseForTopup,
		FixedPrincipalPercentagePerInstallment: postgres.NumericFromFloat64Ptr(p.FixedPrincipalPercentagePerInstallment),
		PrincipalThresholdForLastInstallment:   postgres.NumericFromFloat64(p.PrincipalThresholdForLastInstallment),
		MultiDisburseLoan:                      p.MultiDisburseLoan, MaxTrancheCount: postgres.Int4Ptr(p.MaxTrancheCount),
		OutstandingLoanBalance:                      postgres.NumericFromFloat64Ptr(p.OutstandingLoanBalance),
		AllowFullTermForTranche:                     p.AllowFullTermForTranche,
		DisallowExpectedDisbursements:               p.DisallowExpectedDisbursements,
		AllowApprovedDisbursedAmountsOverApplied:    p.AllowApprovedDisbursedAmountsOverApplied,
		OverAppliedCalculationType:                  postgres.TextPtr(p.OverAppliedCalculationType),
		OverAppliedNumber:                           postgres.Int4Ptr(p.OverAppliedNumber),
		HoldGuaranteeFunds:                          p.HoldGuaranteeFunds,
		MandatoryGuarantee:                          postgres.NumericFromFloat64Ptr(p.MandatoryGuarantee),
		MinimumGuaranteeFromOwnFunds:                postgres.NumericFromFloat64Ptr(p.MinimumGuaranteeFromOwnFunds),
		MinimumGuaranteeFromGuarantor:               postgres.NumericFromFloat64Ptr(p.MinimumGuaranteeFromGuarantor),
		AccountMovesOutOfNpaOnlyOnArrearsCompletion: p.AccountMovesOutOfNPAOnlyOnArrearsCompletion,
		AllowVariableInstallments:                   p.AllowVariableInstallments,
		MinimumGap:                                  postgres.Int4Ptr(p.MinimumGap), MaximumGap: postgres.Int4Ptr(p.MaximumGap),
		EnableDownPayment:                       p.EnableDownPayment,
		DisbursedAmountPercentageForDownPayment: postgres.NumericFromFloat64Ptr(p.DisbursedAmountPercentageForDownPayment),
		EnableAutoRepaymentForDownPayment:       p.EnableAutoRepaymentForDownPayment,
		EnableAccrualActivityPosting:            p.EnableAccrualActivityPosting, IsEqualAmortization: p.IsEqualAmortization,
		DueDaysForRepaymentEvent:          postgres.Int4Ptr(p.DueDaysForRepaymentEvent),
		OverdueDaysForRepaymentEvent:      postgres.Int4Ptr(p.OverDueDaysForRepaymentEvent),
		EnableInstallmentLevelDelinquency: p.EnableInstallmentLevelDelinquency,
		AllowAttributeOverrides:           attrJSON(p.AllowAttributeOverrides),
		CreatedBy:                         postgres.Int8Ptr(&createdBy), LastModifiedBy: postgres.Int8Ptr(&createdBy),
	}
}

func toUpdateParams(p *domain.LoanProduct, userID int64) postgres.UpdateLoanProductParams {
	c := toCreateParams(p, userID)
	modifiedBy := userID
	return postgres.UpdateLoanProductParams{
		ID:   p.ID,
		Name: c.Name, ShortName: c.ShortName, Description: c.Description, ExternalID: c.ExternalID, FundID: c.FundID,
		IncludeInBorrowerCycle: c.IncludeInBorrowerCycle, UseBorrowerCycle: c.UseBorrowerCycle,
		StartDate: c.StartDate, CloseDate: c.CloseDate, CurrencyCode: c.CurrencyCode,
		DigitsAfterDecimal: c.DigitsAfterDecimal, InMultiplesOf: c.InMultiplesOf,
		PrincipalAmount: c.PrincipalAmount, MinPrincipalAmount: c.MinPrincipalAmount, MaxPrincipalAmount: c.MaxPrincipalAmount,
		NumberOfRepayments: c.NumberOfRepayments, MinNumberOfRepayments: c.MinNumberOfRepayments,
		MaxNumberOfRepayments: c.MaxNumberOfRepayments, RepayEvery: c.RepayEvery,
		RepaymentPeriodFrequencyEnum: c.RepaymentPeriodFrequencyEnum,
		FirstRepaymentDayOfMonth:     c.FirstRepaymentDayOfMonth, SecondRepaymentDayOfMonth: c.SecondRepaymentDayOfMonth,
		FixedLength: c.FixedLength, NominalInterestRatePerPeriod: c.NominalInterestRatePerPeriod,
		MinNominalInterestRatePerPeriod: c.MinNominalInterestRatePerPeriod,
		MaxNominalInterestRatePerPeriod: c.MaxNominalInterestRatePerPeriod,
		InterestPeriodFrequencyEnum:     c.InterestPeriodFrequencyEnum, AnnualNominalInterestRate: c.AnnualNominalInterestRate,
		AmortizationMethodEnum: c.AmortizationMethodEnum, InterestMethodEnum: c.InterestMethodEnum,
		InterestCalculatedInPeriodEnum:        c.InterestCalculatedInPeriodEnum,
		AllowPartialPeriodInterestCalculation: c.AllowPartialPeriodInterestCalculation,
		ArrearstoleranceAmount:                c.ArrearstoleranceAmount,
		LoanTransactionStrategyCode:           c.LoanTransactionStrategyCode, LoanTransactionStrategyName: c.LoanTransactionStrategyName,
		GraceOnPrincipalPeriods:             c.GraceOnPrincipalPeriods,
		RecurringMoratoriumPrincipalPeriods: c.RecurringMoratoriumPrincipalPeriods,
		GraceOnInterestPeriods:              c.GraceOnInterestPeriods, GraceInterestFreePeriods: c.GraceInterestFreePeriods,
		GraceOnArrearsAgeing: c.GraceOnArrearsAgeing, OverdueDaysForNpa: c.OverdueDaysForNpa,
		DaysInMonthEnum: c.DaysInMonthEnum, DaysInYearEnum: c.DaysInYearEnum,
		InterestRecalculationEnabled:                 c.InterestRecalculationEnabled,
		MinimumDaysBetweenDisbursalAndFirstRepayment: c.MinimumDaysBetweenDisbursalAndFirstRepayment,
		CanDefineFixedEmiAmount:                      c.CanDefineFixedEmiAmount,
		InstallmentAmountInMultiplesOf:               c.InstallmentAmountInMultiplesOf,
		RepaymentStartDateType:                       c.RepaymentStartDateType, AccountingType: c.AccountingType,
		CanUseForTopup:                         c.CanUseForTopup,
		FixedPrincipalPercentagePerInstallment: c.FixedPrincipalPercentagePerInstallment,
		PrincipalThresholdForLastInstallment:   c.PrincipalThresholdForLastInstallment,
		MultiDisburseLoan:                      c.MultiDisburseLoan, MaxTrancheCount: c.MaxTrancheCount,
		OutstandingLoanBalance: c.OutstandingLoanBalance, AllowFullTermForTranche: c.AllowFullTermForTranche,
		DisallowExpectedDisbursements:            c.DisallowExpectedDisbursements,
		AllowApprovedDisbursedAmountsOverApplied: c.AllowApprovedDisbursedAmountsOverApplied,
		OverAppliedCalculationType:               c.OverAppliedCalculationType, OverAppliedNumber: c.OverAppliedNumber,
		HoldGuaranteeFunds: c.HoldGuaranteeFunds, MandatoryGuarantee: c.MandatoryGuarantee,
		MinimumGuaranteeFromOwnFunds:                c.MinimumGuaranteeFromOwnFunds,
		MinimumGuaranteeFromGuarantor:               c.MinimumGuaranteeFromGuarantor,
		AccountMovesOutOfNpaOnlyOnArrearsCompletion: c.AccountMovesOutOfNpaOnlyOnArrearsCompletion,
		AllowVariableInstallments:                   c.AllowVariableInstallments,
		MinimumGap:                                  c.MinimumGap, MaximumGap: c.MaximumGap,
		EnableDownPayment:                       c.EnableDownPayment,
		DisbursedAmountPercentageForDownPayment: c.DisbursedAmountPercentageForDownPayment,
		EnableAutoRepaymentForDownPayment:       c.EnableAutoRepaymentForDownPayment,
		EnableAccrualActivityPosting:            c.EnableAccrualActivityPosting, IsEqualAmortization: c.IsEqualAmortization,
		DueDaysForRepaymentEvent:          c.DueDaysForRepaymentEvent,
		OverdueDaysForRepaymentEvent:      c.OverdueDaysForRepaymentEvent,
		EnableInstallmentLevelDelinquency: c.EnableInstallmentLevelDelinquency,
		AllowAttributeOverrides:           c.AllowAttributeOverrides,
		LastModifiedBy:                    postgres.Int8Ptr(&modifiedBy),
	}
}
