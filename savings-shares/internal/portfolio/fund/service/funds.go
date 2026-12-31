package service

import (
	"context"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/savings-shares/internal/store/postgres"
)

type FundData struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	ExternalID string `json:"externalId,omitempty"`
}

type FundService struct {
	store *postgres.Store
}

func NewFundService(store *postgres.Store) *FundService { return &FundService{store: store} }

func (s *FundService) ListFunds(ctx context.Context, user *security.AuthenticatedUser) ([]FundData, error) {
	if err := user.ValidateHasReadPermission("FUND"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListFunds(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]FundData, 0, len(rows))
	for _, r := range rows {
		out = append(out, FundData{ID: r.ID, Name: r.Name, ExternalID: r.ExternalID.String})
	}
	return out, nil
}

func (s *FundService) CreateFund(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("FUND"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	if name == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.fund.name.required", "name is required.", "name"),
		}}
	}
	id, err := s.store.Query.CreateFund(ctx, postgres.CreateFundParams{
		Name:       name,
		ExternalID: postgres.Text(cmd.ExtractString("externalId")),
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.fund.duplicate", DefaultUserMessage: "Fund already exists."}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}
