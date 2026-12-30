package transfersvc

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	InvestorStatusPending   = "PENDING"
	InvestorStatusActive    = "ACTIVE"
	InvestorStatusCancelled = "CANCELLED"
	InvestorStatusDeclined  = "DECLINED"
	InvestorStatusBuyback   = "BUYBACK"
)

var allowedInvestorTransitions = map[string]map[string]bool{
	InvestorStatusPending: {
		InvestorStatusActive:    true,
		InvestorStatusCancelled: true,
		InvestorStatusDeclined:  true,
	},
	InvestorStatusActive: {
		InvestorStatusBuyback: true,
	},
}

// ValidateInvestorTransition verifies the external asset owner transfer state machine.
func ValidateInvestorTransition(fromStatus, toStatus string) error {
	from := strings.ToUpper(strings.TrimSpace(fromStatus))
	to := strings.ToUpper(strings.TrimSpace(toStatus))
	nexts, ok := allowedInvestorTransitions[from]
	if !ok || !nexts[to] {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.external.asset.owner.transfer.invalid.transition",
			DefaultUserMessage:       "Invalid external asset owner transfer state transition from " + from + " to " + to + ".",
		}
	}
	return nil
}

type ExternalAssetTransferData struct {
	ID                 int64  `json:"id"`
	ExternalID         string `json:"externalId"`
	OwnerID            int64  `json:"ownerId"`
	OwnerExternalID    string `json:"ownerExternalId"`
	Status             string `json:"status"`
	PurchasePriceRatio string `json:"purchasePriceRatio,omitempty"`
	SettlementDate     string `json:"settlementDate"`
	LoanID             int64  `json:"loanId"`
	EffectiveDateFrom  string `json:"effectiveDateFrom"`
	EffectiveDateTo    string `json:"effectiveDateTo,omitempty"`
}

type InvestorService struct {
	store *postgres.Store
}

func NewInvestorService(store *postgres.Store) *InvestorService {
	return &InvestorService{store: store}
}

func (s *InvestorService) ListTransfers(ctx context.Context, user *security.AuthenticatedUser, loanID int64) ([]ExternalAssetTransferData, error) {
	if err := user.ValidateHasReadPermission("EXTERNAL_ASSET_OWNER_TRANSFER"); err != nil {
		return nil, err
	}
	if loanID > 0 {
		rows, err := s.store.Query.ListExternalAssetTransfersByLoanID(ctx, loanID)
		if err != nil {
			return nil, err
		}
		out := make([]ExternalAssetTransferData, 0, len(rows))
		for _, r := range rows {
			out = append(out, mapInvestorRow(r.ID, r.ExternalID, r.OwnerID, r.OwnerExternalID, r.Status, r.PurchasePriceRatio, r.SettlementDate, r.LoanID, r.EffectiveDateFrom, r.EffectiveDateTo))
		}
		return out, nil
	}
	rows, err := s.store.Query.ListExternalAssetTransfers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ExternalAssetTransferData, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapInvestorRow(r.ID, r.ExternalID, r.OwnerID, r.OwnerExternalID, r.Status, r.PurchasePriceRatio, r.SettlementDate, r.LoanID, r.EffectiveDateFrom, r.EffectiveDateTo))
	}
	return out, nil
}

func (s *InvestorService) GetTransferByExternalID(ctx context.Context, user *security.AuthenticatedUser, externalID string) (*ExternalAssetTransferData, error) {
	if err := user.ValidateHasReadPermission("EXTERNAL_ASSET_OWNER_TRANSFER"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetExternalAssetTransferByExternalID(ctx, strings.TrimSpace(externalID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.external.asset.owner.transfer.not.found",
				DefaultUserMessage:       "External asset owner transfer not found.",
			}
		}
		return nil, err
	}
	d := mapInvestorRow(r.ID, r.ExternalID, r.OwnerID, r.OwnerExternalID, r.Status, r.PurchasePriceRatio, r.SettlementDate, r.LoanID, r.EffectiveDateFrom, r.EffectiveDateTo)
	return &d, nil
}

func (s *InvestorService) InitiateSale(ctx context.Context, user *security.AuthenticatedUser, loanID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("SALE_LOAN"); err != nil {
		return nil, err
	}
	ownerExtID := strings.TrimSpace(cmd.ExtractString("ownerExternalId"))
	transferExtID := strings.TrimSpace(cmd.ExtractString("transferExternalId"))
	if ownerExtID == "" || transferExtID == "" || loanID <= 0 {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.investor.sale.required", "loanId, ownerExternalId, and transferExternalId are required.", "ownerExternalId"),
			},
		}
	}
	settlementDate := time.Now().UTC()
	if sd, err := cmd.LocalDate("settlementDate"); err != nil {
		return nil, err
	} else if sd != nil {
		settlementDate = *sd
	}
	ratio := strings.TrimSpace(cmd.ExtractString("purchasePriceRatio"))
	if ratio != "" {
		dec, err := core.ParseDecimal(ratio)
		if err != nil || !dec.IsPositive() {
			return nil, &core.PlatformApiDataValidationException{
				Errors: []core.ApiParameterError{
					core.ParameterError("validation.msg.investor.ratio.invalid", "purchasePriceRatio must be a positive decimal.", "purchasePriceRatio", ratio),
				},
			}
		}
		ratio = dec.StringFixed(6)
	}
	var id int64
	err := s.store.WithTx(ctx, func(q *postgres.Queries) error {
		ownerID, err := q.UpsertExternalAssetOwner(ctx, ownerExtID)
		if err != nil {
			return err
		}
		tid, err := q.CreateExternalAssetTransfer(ctx, postgres.CreateExternalAssetTransferParams{
			OwnerID:            ownerID,
			ExternalID:         transferExtID,
			Status:             InvestorStatusPending,
			PurchasePriceRatio: postgres.Text(ratio),
			SettlementDate:     postgres.Date(settlementDate),
			LoanID:             loanID,
			EffectiveDateFrom:  postgres.Date(settlementDate),
		})
		if err != nil {
			return err
		}
		id = tid
		return nil
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.external.asset.owner.transfer.duplicate",
				DefaultUserMessage:       "Transfer externalId already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, LoanID: &loanID}, nil
}

func (s *InvestorService) TransitionTransfer(ctx context.Context, user *security.AuthenticatedUser, id int64, command string) (*core.CommandProcessingResult, error) {
	var targetStatus string
	switch strings.ToLower(strings.TrimSpace(command)) {
	case "activate", "settle":
		if err := user.ValidateHasPermissionTo("SALE_LOAN"); err != nil {
			return nil, err
		}
		targetStatus = InvestorStatusActive
	case "cancel":
		if err := user.ValidateHasPermissionTo("CANCEL_TRANSFER_LOAN"); err != nil {
			return nil, err
		}
		targetStatus = InvestorStatusCancelled
	case "decline":
		if err := user.ValidateHasPermissionTo("CANCEL_TRANSFER_LOAN"); err != nil {
			return nil, err
		}
		targetStatus = InvestorStatusDeclined
	case "buyback":
		if err := user.ValidateHasPermissionTo("BUYBACK_LOAN"); err != nil {
			return nil, err
		}
		targetStatus = InvestorStatusBuyback
	default:
		return nil, &core.UnrecognizedQueryParamException{Key: "command", Value: command, SupportedValues: []any{"activate", "cancel", "decline", "buyback"}}
	}
	existing, err := s.store.Query.GetExternalAssetTransferByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.external.asset.owner.transfer.not.found",
				DefaultUserMessage:       "External asset owner transfer not found.",
			}
		}
		return nil, err
	}
	if err := ValidateInvestorTransition(existing.Status, targetStatus); err != nil {
		return nil, err
	}
	if err := s.store.Query.UpdateExternalAssetTransferStatus(ctx, postgres.UpdateExternalAssetTransferStatusParams{
		ID: id, Status: targetStatus,
	}); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, LoanID: &existing.LoanID}, nil
}

func mapInvestorRow(id int64, extID string, ownerID int64, ownerExtID, status string, ratio pgtype.Text,
	settlementDate pgtype.Date, loanID int64, effFrom, effTo pgtype.Date) ExternalAssetTransferData {
	d := ExternalAssetTransferData{
		ID:                 id,
		ExternalID:         extID,
		OwnerID:            ownerID,
		OwnerExternalID:    ownerExtID,
		Status:             status,
		PurchasePriceRatio: ratio.String,
		SettlementDate:     settlementDate.Time.Format("2006-01-02"),
		LoanID:             loanID,
		EffectiveDateFrom:  effFrom.Time.Format("2006-01-02"),
	}
	if effTo.Valid {
		d.EffectiveDateTo = effTo.Time.Format("2006-01-02")
	}
	return d
}
