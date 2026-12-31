package notifsvc

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/store/postgres"
)

type SMSData struct {
	ID        int64  `json:"id"`
	Status    int32  `json:"status"`
	MobileNo  string `json:"mobileNo"`
	Message   string `json:"message"`
	CreatedAt string `json:"createdAt"`
}

type InteropIdentifierData struct {
	ID        int64  `json:"id"`
	AccountID int64  `json:"accountId"`
	Type      string `json:"idType"`
	Value     string `json:"idValue"`
	SubValue  string `json:"subIdOrType,omitempty"`
}

type SMSAndInteropService struct {
	store *postgres.Store
}

func NewSMSAndInteropService(store *postgres.Store) *SMSAndInteropService {
	return &SMSAndInteropService{store: store}
}

func (s *SMSAndInteropService) ListSMS(ctx context.Context, user *security.AuthenticatedUser, limit, offset int32) ([]SMSData, error) {
	if err := user.ValidateHasReadPermission("SMS"); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.store.Query.ListOutboundSMS(ctx, postgres.ListOutboundSMSParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]SMSData, 0, len(rows))
	for _, r := range rows {
		out = append(out, SMSData{
			ID: r.ID, Status: r.StatusEnum, MobileNo: r.MobileNo, Message: r.Message,
			CreatedAt: r.CreatedAt.Time.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

func (s *SMSAndInteropService) QueueSMS(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("SMS"); err != nil {
		return nil, err
	}
	mobile := strings.TrimSpace(cmd.ExtractString("mobileNo"))
	msg := strings.TrimSpace(cmd.ExtractString("message"))
	if mobile == "" || msg == "" {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.sms.required", "mobileNo and message are required.", "mobileNo"),
			},
		}
	}
	id, err := s.store.Query.CreateOutboundSMS(ctx, postgres.CreateOutboundSMSParams{
		ClientID:   optInt8(cmd.ExtractLong("clientId")),
		GroupID:    optInt8(cmd.ExtractLong("groupId")),
		StaffID:    optInt8(cmd.ExtractLong("staffId")),
		MobileNo:   mobile,
		Message:    msg,
		ExternalID: postgres.Text(cmd.ExtractString("externalId")),
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *SMSAndInteropService) GetInteropParty(ctx context.Context, user *security.AuthenticatedUser, idType, idValue string) (*InteropIdentifierData, error) {
	if err := user.ValidateHasReadPermission("INTEROPERATION"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetInteropIdentifier(ctx, postgres.GetInteropIdentifierParams{
		Type:   strings.ToUpper(strings.TrimSpace(idType)),
		AValue: strings.TrimSpace(idValue),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.interop.identifier.not.found",
				DefaultUserMessage:       "Interoperation party identifier not found.",
			}
		}
		return nil, err
	}
	return &InteropIdentifierData{
		ID: r.ID, AccountID: r.AccountID, Type: r.Type, Value: r.AValue, SubValue: r.SubValueOrType.String,
	}, nil
}

func (s *SMSAndInteropService) RegisterInteropParty(ctx context.Context, user *security.AuthenticatedUser, idType, idValue string, accountID int64, subValue string) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("INTEROPERATION"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(idType) == "" || strings.TrimSpace(idValue) == "" || accountID <= 0 {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.interop.required", "idType, idValue, and accountId are required.", "accountId"),
			},
		}
	}
	id, err := s.store.Query.CreateInteropIdentifier(ctx, postgres.CreateInteropIdentifierParams{
		AccountID:      accountID,
		Type:           strings.ToUpper(strings.TrimSpace(idType)),
		AValue:         strings.TrimSpace(idValue),
		SubValueOrType: postgres.Text(subValue),
		CreatedBy:      postgres.Text(user.Data.Username),
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.interop.identifier.duplicate",
				DefaultUserMessage:       "Interoperation party identifier already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *SMSAndInteropService) ListCreditBureaus(ctx context.Context, user *security.AuthenticatedUser) ([]map[string]any, error) {
	if err := user.ValidateHasReadPermission("CREDITBUREAU"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListCreditBureaus(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"id":                r.ID,
			"name":              r.Name,
			"product":           r.Product,
			"country":           r.Country,
			"implementationKey": r.ImplementationKey,
			"isActive":          r.IsActive,
		})
	}
	return out, nil
}

func optInt8(p *int64) pgtype.Int8 {
	if p == nil || *p <= 0 {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *p, Valid: true}
}
