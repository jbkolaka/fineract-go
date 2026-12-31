package service

import (
	"context"

	"github.com/jbkolaka/fineract-go/accounting/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5/pgtype"
)

type ProductMappingData struct {
	ID                   int64  `json:"id"`
	GLAccountID          *int64 `json:"glAccountId,omitempty"`
	GLCode               string `json:"glCode,omitempty"`
	GLAccountName        string `json:"glAccountName,omitempty"`
	ProductID            *int64 `json:"productId,omitempty"`
	ProductType          *int16 `json:"productType,omitempty"`
	PaymentType          *int32 `json:"paymentType,omitempty"`
	ChargeID             *int64 `json:"chargeId,omitempty"`
	FinancialAccountType *int16 `json:"financialAccountType,omitempty"`
}

type ProductMappingService struct {
	store *postgres.Store
}

func NewProductMappingService(store *postgres.Store) *ProductMappingService {
	return &ProductMappingService{store: store}
}

func (s *ProductMappingService) List(ctx context.Context, user *security.AuthenticatedUser, productID *int64, productType *int16) ([]ProductMappingData, error) {
	if err := user.ValidateHasReadPermission("ACCOUNTINGRULE"); err != nil {
		return nil, err
	}
	params := postgres.ListProductMappingsParams{}
	if productID != nil {
		params.ProductID = pgtype.Int8{Int64: *productID, Valid: true}
	}
	if productType != nil {
		params.ProductType = pgtype.Int2{Int16: *productType, Valid: true}
	}
	rows, err := s.store.Query.ListProductMappings(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]ProductMappingData, 0, len(rows))
	for _, r := range rows {
		d := ProductMappingData{ID: r.ID, GLCode: r.GlCode.String, GLAccountName: r.GlAccountName.String}
		if r.GlAccountID.Valid {
			v := r.GlAccountID.Int64
			d.GLAccountID = &v
		}
		if r.ProductID.Valid {
			v := r.ProductID.Int64
			d.ProductID = &v
		}
		if r.ProductType.Valid {
			v := r.ProductType.Int16
			d.ProductType = &v
		}
		if r.PaymentType.Valid {
			v := r.PaymentType.Int32
			d.PaymentType = &v
		}
		if r.ChargeID.Valid {
			v := r.ChargeID.Int64
			d.ChargeID = &v
		}
		if r.FinancialAccountType.Valid {
			v := r.FinancialAccountType.Int16
			d.FinancialAccountType = &v
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *ProductMappingService) Create(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("ACCOUNTINGRULE"); err != nil {
		return nil, err
	}
	glID := cmd.ExtractLong("glAccountId")
	prodID := cmd.ExtractLong("productId")
	prodType := cmd.ExtractIntegerSansLocale("productType")
	if glID == nil || prodID == nil || prodType == nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.productmapping.required", "glAccountId, productId, and productType are required.", "glAccountId"),
		}}
	}
	params := postgres.CreateProductMappingParams{
		GlAccountID: pgtype.Int8{Int64: *glID, Valid: true},
		ProductID:   pgtype.Int8{Int64: *prodID, Valid: true},
		ProductType: pgtype.Int2{Int16: int16(*prodType), Valid: true},
	}
	if pt := cmd.ExtractIntegerSansLocale("paymentTypeId"); pt != nil {
		params.PaymentType = pgtype.Int4{Int32: int32(*pt), Valid: true}
	}
	if cid := cmd.ExtractLong("chargeId"); cid != nil {
		params.ChargeID = pgtype.Int8{Int64: *cid, Valid: true}
	}
	if fat := cmd.ExtractIntegerSansLocale("financialAccountType"); fat != nil {
		params.FinancialAccountType = pgtype.Int2{Int16: int16(*fat), Valid: true}
	}
	id, err := s.store.Query.CreateProductMapping(ctx, params)
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *ProductMappingService) Delete(ctx context.Context, user *security.AuthenticatedUser, id int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasDeletePermission("ACCOUNTINGRULE"); err != nil {
		return nil, err
	}
	n, err := s.store.Query.DeleteProductMapping(ctx, id)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.productmapping.id.invalid", DefaultUserMessage: "Product mapping not found."}
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}
