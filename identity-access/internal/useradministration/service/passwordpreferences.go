package service

import (
	"context"
	"errors"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/identity-access/internal/store/postgres"
	"github.com/jackc/pgx/v5"
)

// PasswordValidationPolicyData mirrors org.apache.fineract.useradministration.data.PasswordValidationPolicyData.
type PasswordValidationPolicyData struct {
	ID          int32  `json:"id"`
	Description string `json:"description"`
	Active      bool   `json:"active"`
	Key         string `json:"key"`
	Regex       string `json:"regex,omitempty"`
}

// PasswordPreferencesService translates PasswordPreferencesRead/WritePlatformService.
type PasswordPreferencesService struct {
	store *postgres.Store
}

func NewPasswordPreferencesService(store *postgres.Store) *PasswordPreferencesService {
	return &PasswordPreferencesService{store: store}
}

func (s *PasswordPreferencesService) RetrieveActivePolicy(ctx context.Context) (*PasswordValidationPolicyData, error) {
	row, err := s.store.Query.GetActivePasswordValidationPolicy(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.password.validation.policy.not.found",
				DefaultUserMessage:       "No active password validation policy found.",
			}
		}
		return nil, err
	}
	return &PasswordValidationPolicyData{
		ID:          row.ID,
		Description: row.Description,
		Active:      row.Active,
		Key:         row.Key,
		Regex:       row.Regex,
	}, nil
}

func (s *PasswordPreferencesService) RetrieveAllPolicies(ctx context.Context) ([]PasswordValidationPolicyData, error) {
	rows, err := s.store.Query.ListPasswordValidationPolicies(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PasswordValidationPolicyData, 0, len(rows))
	for _, row := range rows {
		out = append(out, PasswordValidationPolicyData{
			ID:          row.ID,
			Description: row.Description,
			Active:      row.Active,
			Key:         row.Key,
			Regex:       row.Regex,
		})
	}
	return out, nil
}

func (s *PasswordPreferencesService) UpdateActivePolicy(ctx context.Context, user *security.AuthenticatedUser, policyID int32) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("UPDATE_PASSWORD_PREFERENCES"); err != nil {
		return nil, err
	}
	policies, err := s.store.Query.ListPasswordValidationPolicies(ctx)
	if err != nil {
		return nil, err
	}
	found := false
	for _, p := range policies {
		if p.ID == policyID {
			found = true
			break
		}
	}
	if !found {
		return nil, &core.ResourceNotFoundException{
			GlobalisationMessageCode: "error.msg.password.validation.policy.id.invalid",
			DefaultUserMessage:       "Password validation policy does not exist.",
			Args:                     []any{policyID},
		}
	}
	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := postgres.New(tx)
	for _, p := range policies {
		if err := q.UpdatePasswordValidationPolicyActive(ctx, postgres.UpdatePasswordValidationPolicyActiveParams{
			ID:     p.ID,
			Active: p.ID == policyID,
		}); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	id64 := int64(policyID)
	return &core.CommandProcessingResult{ResourceID: &id64}, nil
}
