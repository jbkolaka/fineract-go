package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jbkolaka/fineract-go/charges-pricing/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ChargeCalculationType mirrors Fineract's ChargeCalculationType enum.
const (
	CalcFlat                  int16 = 1
	CalcPercentOfAmount       int16 = 2
	CalcPercentOfAmountAndInt int16 = 3
	CalcPercentOfInterest     int16 = 4
	CalcPercentOfDisbursement int16 = 5
)

// ChargeData mirrors org.apache.fineract.portfolio.charge.data.ChargeData.
type ChargeData struct {
	ID                    int64  `json:"id"`
	Name                  string `json:"name"`
	CurrencyCode          string `json:"currencyCode"`
	ChargeAppliesTo       int16  `json:"chargeAppliesTo"`
	ChargeTimeType        int16  `json:"chargeTimeType"`
	ChargeCalculationType int16  `json:"chargeCalculationType"`
	ChargePaymentMode     int16  `json:"chargePaymentMode"`
	Amount                string `json:"amount"`
	MinCap                string `json:"minCap,omitempty"`
	MaxCap                string `json:"maxCap,omitempty"`
	Penalty               bool   `json:"penalty"`
	Active                bool   `json:"active"`
	TaxGroupID            *int64 `json:"taxGroupId,omitempty"`
}

// CalculateChargeAmount computes a charge using exact arbitrary-precision decimal math
// and applies optional minCap/maxCap bounds (rounding HALF_EVEN to scale digits).
func CalculateChargeAmount(calcType int16, rateOrFlat, principal, interest core.Decimal, minCap, maxCap *core.Decimal, scale int) (core.Decimal, error) {
	hundred := core.DecimalFromInt64(100)
	var raw core.Decimal
	switch calcType {
	case CalcFlat:
		raw = rateOrFlat
	case CalcPercentOfAmount, CalcPercentOfDisbursement:
		pct, err := rateOrFlat.Div(hundred)
		if err != nil {
			return core.Decimal{}, err
		}
		raw = principal.Mul(pct)
	case CalcPercentOfInterest:
		pct, err := rateOrFlat.Div(hundred)
		if err != nil {
			return core.Decimal{}, err
		}
		raw = interest.Mul(pct)
	case CalcPercentOfAmountAndInt:
		pct, err := rateOrFlat.Div(hundred)
		if err != nil {
			return core.Decimal{}, err
		}
		raw = principal.Add(interest).Mul(pct)
	default:
		return core.Decimal{}, fmt.Errorf("unsupported charge calculation type: %d", calcType)
	}
	if minCap != nil && raw.Cmp(*minCap) < 0 {
		raw = *minCap
	}
	if maxCap != nil && raw.Cmp(*maxCap) > 0 {
		raw = *maxCap
	}
	return raw.Round(scale, core.RoundingHalfEven), nil
}

// ChargeService translates ChargeReadPlatformService and ChargeWritePlatformService.
type ChargeService struct {
	store *postgres.Store
}

func NewChargeService(store *postgres.Store) *ChargeService {
	return &ChargeService{store: store}
}

func (s *ChargeService) ListCharges(ctx context.Context, user *security.AuthenticatedUser) ([]ChargeData, error) {
	if err := user.ValidateHasReadPermission("CHARGE"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListCharges(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ChargeData, 0, len(rows))
	for _, r := range rows {
		d := ChargeData{
			ID: r.ID, Name: r.Name, CurrencyCode: r.CurrencyCode,
			ChargeAppliesTo: r.ChargeAppliesToEnum, ChargeTimeType: r.ChargeTimeEnum,
			ChargeCalculationType: r.ChargeCalculationEnum, ChargePaymentMode: r.ChargePaymentModeEnum,
			Amount: r.Amount, MinCap: r.MinCap, MaxCap: r.MaxCap,
			Penalty: r.IsPenalty, Active: r.IsActive,
		}
		if r.TaxGroupID.Valid {
			v := r.TaxGroupID.Int64
			d.TaxGroupID = &v
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *ChargeService) GetCharge(ctx context.Context, user *security.AuthenticatedUser, id int64) (*ChargeData, error) {
	if err := user.ValidateHasReadPermission("CHARGE"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetChargeByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.charge.id.invalid", DefaultUserMessage: "Charge not found."}
		}
		return nil, err
	}
	d := &ChargeData{
		ID: r.ID, Name: r.Name, CurrencyCode: r.CurrencyCode,
		ChargeAppliesTo: r.ChargeAppliesToEnum, ChargeTimeType: r.ChargeTimeEnum,
		ChargeCalculationType: r.ChargeCalculationEnum, ChargePaymentMode: r.ChargePaymentModeEnum,
		Amount: r.Amount, MinCap: r.MinCap, MaxCap: r.MaxCap,
		Penalty: r.IsPenalty, Active: r.IsActive,
	}
	if r.TaxGroupID.Valid {
		v := r.TaxGroupID.Int64
		d.TaxGroupID = &v
	}
	return d, nil
}

func (s *ChargeService) CreateCharge(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("CHARGE"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	currency := strings.ToUpper(cmd.ExtractString("currencyCode"))
	amountStr := extractDecimalString(cmd, "amount")
	if name == "" || currency == "" || amountStr == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.charge.required", "name, currencyCode, and amount are required.", "amount"),
		}}
	}
	dec, err := core.ParseDecimal(amountStr)
	if err != nil || !dec.IsPositive() {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.charge.amount.invalid", "amount must be a positive decimal.", "amount"),
		}}
	}
	appliesTo := int16(1)
	if v := cmd.ExtractIntegerSansLocale("chargeAppliesTo"); v != nil {
		appliesTo = int16(*v)
	}
	timeType := int16(1)
	if v := cmd.ExtractIntegerSansLocale("chargeTimeType"); v != nil {
		timeType = int16(*v)
	}
	calcType := int16(1)
	if v := cmd.ExtractIntegerSansLocale("chargeCalculationType"); v != nil {
		calcType = int16(*v)
	}
	payMode := int16(0)
	if v := cmd.ExtractIntegerSansLocale("chargePaymentMode"); v != nil {
		payMode = int16(*v)
	}
	active := true
	if b := cmd.ExtractBoolean("active"); b != nil {
		active = *b
	}
	var taxGroup pgtype.Int8
	if tg := cmd.ExtractLong("taxGroupId"); tg != nil && *tg > 0 {
		taxGroup = pgtype.Int8{Int64: *tg, Valid: true}
	}
	id, err := s.store.Query.CreateCharge(ctx, postgres.CreateChargeParams{
		Name:                  name,
		CurrencyCode:          currency,
		ChargeAppliesToEnum:   appliesTo,
		ChargeTimeEnum:        timeType,
		ChargeCalculationEnum: calcType,
		ChargePaymentModeEnum: payMode,
		Amount:                dec.StringFixed(6),
		MinCap:                extractDecimalString(cmd, "minCap"),
		MaxCap:                extractDecimalString(cmd, "maxCap"),
		IsPenalty:             cmd.BooleanPrimitiveValueOfParameterNamed("penalty"),
		IsActive:              active,
		TaxGroupID:            taxGroup,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.charge.duplicate.name", DefaultUserMessage: "Charge with this name already exists."}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *ChargeService) DeleteCharge(ctx context.Context, user *security.AuthenticatedUser, id int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasDeletePermission("CHARGE"); err != nil {
		return nil, err
	}
	n, err := s.store.Query.SoftDeleteCharge(ctx, id)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.charge.id.invalid", DefaultUserMessage: "Charge not found."}
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func extractDecimalString(cmd *core.JsonCommand, key string) string {
	v, ok := cmd.Value[key]
	if !ok || v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	default:
		return fmt.Sprintf("%v", x)
	}
}
