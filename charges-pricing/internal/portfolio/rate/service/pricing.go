package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/jbkolaka/fineract-go/charges-pricing/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

type RateData struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Percentage   string `json:"percentage"`
	ProductApply int16  `json:"productApply"`
	Active       bool   `json:"active"`
}

type FloatingRateData struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	IsBaseLendingRate bool   `json:"isBaseLendingRate"`
	IsActive          bool   `json:"isActive"`
}

type PaymentTypeData struct {
	ID            int32  `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	IsCashPayment bool   `json:"isCashPayment"`
	Position      int32  `json:"position"`
}

type PricingService struct {
	store *postgres.Store
}

func NewPricingService(store *postgres.Store) *PricingService {
	return &PricingService{store: store}
}

func (s *PricingService) ListRates(ctx context.Context, user *security.AuthenticatedUser) ([]RateData, error) {
	if err := user.ValidateHasReadPermission("RATE"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListRates(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]RateData, 0, len(rows))
	for _, r := range rows {
		out = append(out, RateData{ID: r.ID, Name: r.Name, Percentage: r.Percentage, ProductApply: r.ProductApply, Active: r.Active})
	}
	return out, nil
}

func (s *PricingService) CreateRate(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("RATE"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	if name == "" || cmd.Value["percentage"] == nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.rate.required", "name and percentage are required.", "percentage"),
		}}
	}
	pct, err := core.ParseDecimal(strings.TrimSpace(fmt.Sprintf("%v", cmd.Value["percentage"])))
	if err != nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.rate.percentage.invalid", "Invalid percentage decimal.", "percentage"),
		}}
	}
	apply := int16(1)
	if v := cmd.ExtractIntegerSansLocale("productApply"); v != nil {
		apply = int16(*v)
	}
	active := true
	if b := cmd.ExtractBoolean("active"); b != nil {
		active = *b
	}
	id, err := s.store.Query.CreateRate(ctx, postgres.CreateRateParams{
		Name: name, Percentage: pct.StringFixed(6), ProductApply: apply, Active: active,
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *PricingService) ListFloatingRates(ctx context.Context, user *security.AuthenticatedUser) ([]FloatingRateData, error) {
	if err := user.ValidateHasReadPermission("FLOATINGRATE"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListFloatingRates(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]FloatingRateData, 0, len(rows))
	for _, r := range rows {
		out = append(out, FloatingRateData{ID: r.ID, Name: r.Name, IsBaseLendingRate: r.IsBaseLendingRate, IsActive: r.IsActive})
	}
	return out, nil
}

func (s *PricingService) CreateFloatingRate(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("FLOATINGRATE"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	if name == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.floatingrate.name.required", "name is required.", "name"),
		}}
	}
	active := true
	if b := cmd.ExtractBoolean("isActive"); b != nil {
		active = *b
	}
	id, err := s.store.Query.CreateFloatingRate(ctx, postgres.CreateFloatingRateParams{
		Name: name, IsBaseLendingRate: cmd.BooleanPrimitiveValueOfParameterNamed("isBaseLendingRate"), IsActive: active,
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *PricingService) ListPaymentTypes(ctx context.Context, user *security.AuthenticatedUser) ([]PaymentTypeData, error) {
	if err := user.ValidateHasReadPermission("PAYMENTTYPE"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListPaymentTypes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PaymentTypeData, 0, len(rows))
	for _, r := range rows {
		out = append(out, PaymentTypeData{
			ID: r.ID, Name: r.Value, Description: r.Description.String,
			IsCashPayment: r.IsCashPayment, Position: r.OrderPosition,
		})
	}
	return out, nil
}

func (s *PricingService) CreatePaymentType(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("PAYMENTTYPE"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	if name == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.paymenttype.name.required", "name is required.", "name"),
		}}
	}
	var pos int32
	if p := cmd.ExtractIntegerSansLocale("position"); p != nil {
		pos = int32(*p)
	}
	id32, err := s.store.Query.CreatePaymentType(ctx, postgres.CreatePaymentTypeParams{
		Value:           name,
		Description:     postgres.Text(cmd.ExtractString("description")),
		IsCashPayment:   cmd.BooleanPrimitiveValueOfParameterNamed("isCashPayment"),
		OrderPosition:   pos,
		IsSystemDefined: false,
		CodeName:        postgres.Text(cmd.ExtractString("codeName")),
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.paymenttype.duplicate", DefaultUserMessage: "Payment type already exists."}
		}
		return nil, err
	}
	id := int64(id32)
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *PricingService) DeletePaymentType(ctx context.Context, user *security.AuthenticatedUser, id int32) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasDeletePermission("PAYMENTTYPE"); err != nil {
		return nil, err
	}
	n, err := s.store.Query.DeletePaymentType(ctx, id)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.paymenttype.id.invalid", DefaultUserMessage: "Payment type not found."}
	}
	id64 := int64(id)
	return &core.CommandProcessingResult{ResourceID: &id64}, nil
}
