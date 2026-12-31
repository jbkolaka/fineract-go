package batchcobsvc

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/batch-cob/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	ProcessingResultProcessed        int16 = 1
	ProcessingResultAwaitingApproval int16 = 2
	ProcessingResultRejected         int16 = 3
)

type AuditData struct {
	ID               int64  `json:"id"`
	ActionName       string `json:"actionName"`
	EntityName       string `json:"entityName"`
	ResourceID       *int64 `json:"resourceId,omitempty"`
	CommandAsJSON    string `json:"commandAsJson,omitempty"`
	MakerID          int64  `json:"makerId"`
	MadeOnDate       string `json:"madeOnDate"`
	CheckerID        *int64 `json:"checkerId,omitempty"`
	CheckedOnDate    string `json:"checkedOnDate,omitempty"`
	ProcessingResult int16  `json:"processingResult"`
	Status           string `json:"status"`
}

// ValidateMakerCheckerDecision prevents self-approval and enforces awaiting-approval state.
func ValidateMakerCheckerDecision(currentResult int16, makerID, checkerID int64) error {
	if currentResult != ProcessingResultAwaitingApproval {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.command.not.awaiting.approval",
			DefaultUserMessage:       "Command is not awaiting maker-checker approval.",
		}
	}
	if makerID == checkerID {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.command.self.approval.not.allowed",
			DefaultUserMessage:       "Maker cannot approve or reject their own command.",
		}
	}
	return nil
}

type CommandAuditService struct {
	store *postgres.Store
}

func NewCommandAuditService(store *postgres.Store) *CommandAuditService {
	return &CommandAuditService{store: store}
}

func (s *CommandAuditService) ListAudits(ctx context.Context, user *security.AuthenticatedUser, limit, offset int32) ([]AuditData, error) {
	if err := user.ValidateHasPermissionTo("READ_AUDIT"); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.store.Query.ListAudits(ctx, postgres.ListAuditsParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]AuditData, 0, len(rows))
	for _, r := range rows {
		out = append(out, AuditData{
			ID:               r.ID,
			ActionName:       r.ActionName,
			EntityName:       r.EntityName,
			ResourceID:       int8Ptr(r.ResourceID),
			MakerID:          r.MakerID,
			MadeOnDate:       r.MadeOnDate.Time.UTC().Format(time.RFC3339),
			CheckerID:        int8Ptr(r.CheckerID),
			CheckedOnDate:    formatOptTime(r.CheckedOnDate),
			ProcessingResult: r.ProcessingResultEnum,
			Status:           r.Status,
		})
	}
	return out, nil
}

func (s *CommandAuditService) GetAudit(ctx context.Context, user *security.AuthenticatedUser, id int64) (*AuditData, error) {
	if err := user.ValidateHasPermissionTo("READ_AUDIT"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetCommandSourceByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.audit.id.invalid",
				DefaultUserMessage:       "Audit record not found.",
			}
		}
		return nil, err
	}
	return &AuditData{
		ID:               r.ID,
		ActionName:       r.ActionName,
		EntityName:       r.EntityName,
		ResourceID:       int8Ptr(r.ResourceID),
		CommandAsJSON:    r.CommandAsJson,
		MakerID:          r.MakerID,
		MadeOnDate:       r.MadeOnDate.Time.UTC().Format(time.RFC3339),
		CheckerID:        int8Ptr(r.CheckerID),
		CheckedOnDate:    formatOptTime(r.CheckedOnDate),
		ProcessingResult: r.ProcessingResultEnum,
		Status:           r.Status,
	}, nil
}

func (s *CommandAuditService) ListMakerCheckers(ctx context.Context, user *security.AuthenticatedUser, limit, offset int32) ([]AuditData, error) {
	if err := user.ValidateHasPermissionTo("READ_MAKERCHECKER"); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.store.Query.ListMakerCheckers(ctx, postgres.ListMakerCheckersParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]AuditData, 0, len(rows))
	for _, r := range rows {
		out = append(out, AuditData{
			ID:               r.ID,
			ActionName:       r.ActionName,
			EntityName:       r.EntityName,
			ResourceID:       int8Ptr(r.ResourceID),
			CommandAsJSON:    r.CommandAsJson,
			MakerID:          r.MakerID,
			MadeOnDate:       r.MadeOnDate.Time.UTC().Format(time.RFC3339),
			ProcessingResult: r.ProcessingResultEnum,
			Status:           r.Status,
		})
	}
	return out, nil
}

func (s *CommandAuditService) DecideMakerChecker(ctx context.Context, user *security.AuthenticatedUser, id int64, command string) (*core.CommandProcessingResult, error) {
	cmd := strings.ToLower(strings.TrimSpace(command))
	var nextResult int16
	var nextStatus string
	switch cmd {
	case "approve":
		if err := user.ValidateHasPermissionTo("APPROVE_MAKERCHECKER"); err != nil {
			return nil, err
		}
		nextResult = ProcessingResultProcessed
		nextStatus = "APPROVED"
	case "reject":
		if err := user.ValidateHasPermissionTo("REJECT_MAKERCHECKER"); err != nil {
			return nil, err
		}
		nextResult = ProcessingResultRejected
		nextStatus = "REJECTED"
	default:
		return nil, &core.UnrecognizedQueryParamException{Key: "command", Value: command, SupportedValues: []any{"approve", "reject"}}
	}
	existing, err := s.store.Query.GetCommandSourceByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.makerchecker.id.invalid",
				DefaultUserMessage:       "Maker-checker entry not found.",
			}
		}
		return nil, err
	}
	if err := ValidateMakerCheckerDecision(existing.ProcessingResultEnum, existing.MakerID, user.Data.UserID); err != nil {
		return nil, err
	}
	if err := s.store.Query.UpdateMakerCheckerResult(ctx, postgres.UpdateMakerCheckerResultParams{
		ID:                   id,
		CheckerID:            pgtype.Int8{Int64: user.Data.UserID, Valid: true},
		ProcessingResultEnum: nextResult,
		Status:               nextStatus,
	}); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *CommandAuditService) DeleteMakerChecker(ctx context.Context, user *security.AuthenticatedUser, id int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("DELETE_MAKERCHECKER"); err != nil {
		return nil, err
	}
	if err := s.store.Query.DeleteMakerChecker(ctx, id); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	x := v.Int64
	return &x
}

func formatOptTime(t pgtype.Timestamptz) string {
	if !t.Valid {
		return ""
	}
	return t.Time.UTC().Format(time.RFC3339)
}
