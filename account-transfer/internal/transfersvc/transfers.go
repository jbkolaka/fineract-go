package transfersvc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	TransferTypeAccountTransfer  int16 = 1
	TransferTypeLoanRepayment    int16 = 2
	TransferTypeRefundByTransfer int16 = 3

	TransferStatusPending     = "PENDING"
	TransferStatusCompleted   = "COMPLETED"
	TransferStatusCompensated = "COMPENSATED"
	TransferStatusReversed    = "REVERSED"
	TransferStatusFailed      = "FAILED"
)

type TransferData struct {
	ID                       int64  `json:"id"`
	AccountTransferDetailsID int64  `json:"accountTransferDetailsId"`
	TransactionDate          string `json:"transferDate"`
	CurrencyCode             string `json:"currencyCode"`
	Amount                   string `json:"transferAmount"`
	Description              string `json:"transferDescription,omitempty"`
	Reversed                 bool   `json:"reversed"`
	Status                   string `json:"status"`
	FromOfficeID             int64  `json:"fromOfficeId"`
	FromClientID             int64  `json:"fromClientId"`
	FromSavingsAccountID     *int64 `json:"fromSavingsAccountId,omitempty"`
	FromLoanAccountID        *int64 `json:"fromLoanAccountId,omitempty"`
	ToOfficeID               int64  `json:"toOfficeId"`
	ToClientID               int64  `json:"toClientId"`
	ToSavingsAccountID       *int64 `json:"toSavingsAccountId,omitempty"`
	ToLoanAccountID          *int64 `json:"toLoanAccountId,omitempty"`
	TransferType             int16  `json:"transferType"`
}

// ValidateTransferAmount parses and validates an exact positive transfer amount.
func ValidateTransferAmount(raw string) (core.Decimal, error) {
	amt, err := core.ParseDecimal(raw)
	if err != nil || !amt.IsPositive() {
		return core.Decimal{}, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.accounttransfer.amount.invalid", "transferAmount must be a positive decimal.", "transferAmount", raw),
			},
		}
	}
	return amt, nil
}

// TransferSagaRequest describes the validated legs for a distributed transfer.
type TransferSagaRequest struct {
	TransferID           int64
	IdempotencyKey       string
	CurrencyCode         string
	Amount               core.Decimal
	FromSavingsAccountID *int64
	FromLoanAccountID    *int64
	ToSavingsAccountID   *int64
	ToLoanAccountID      *int64
	TransferType         int16
}

// SagaExecutor executes cross-service debit/credit legs with compensation hooks.
// When nil, transfers complete locally in PENDING->COMPLETED state for standalone runs.
type SagaExecutor interface {
	ExecuteDebitLeg(ctx context.Context, req TransferSagaRequest) error
	ExecuteCreditLeg(ctx context.Context, req TransferSagaRequest) error
	CompensateDebitLeg(ctx context.Context, req TransferSagaRequest) error
}

type TransferService struct {
	store *postgres.Store
	saga  SagaExecutor
}

func NewTransferService(store *postgres.Store, saga SagaExecutor) *TransferService {
	return &TransferService{store: store, saga: saga}
}

func (s *TransferService) ListTransfers(ctx context.Context, user *security.AuthenticatedUser, limit, offset int32) ([]TransferData, error) {
	if err := user.ValidateHasReadPermission("ACCOUNTTRANSFER"); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.store.Query.ListTransfers(ctx, postgres.ListTransfersParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]TransferData, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapTransferRow(r.ID, r.AccountTransferDetailsID, r.TransactionDate, r.CurrencyCode, r.Amount, r.Description, r.IsReversed, r.Status,
			r.FromOfficeID, r.FromClientID, r.FromSavingsAccountID, r.FromLoanAccountID,
			r.ToOfficeID, r.ToClientID, r.ToSavingsAccountID, r.ToLoanAccountID, r.TransferType))
	}
	return out, nil
}

func (s *TransferService) GetTransfer(ctx context.Context, user *security.AuthenticatedUser, id int64) (*TransferData, error) {
	if err := user.ValidateHasReadPermission("ACCOUNTTRANSFER"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetTransferByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.accounttransfer.id.invalid",
				DefaultUserMessage:       "Account transfer not found.",
			}
		}
		return nil, err
	}
	d := mapTransferRow(r.ID, r.AccountTransferDetailsID, r.TransactionDate, r.CurrencyCode, r.Amount, r.Description, r.IsReversed, r.Status,
		r.FromOfficeID, r.FromClientID, r.FromSavingsAccountID, r.FromLoanAccountID,
		r.ToOfficeID, r.ToClientID, r.ToSavingsAccountID, r.ToLoanAccountID, r.TransferType)
	return &d, nil
}

func (s *TransferService) CreateTransfer(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand, transferType int16) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("ACCOUNTTRANSFER"); err != nil {
		return nil, err
	}
	idemKey := strings.TrimSpace(core.IdempotencyKeyFromContext(ctx))
	if idemKey == "" {
		idemKey = strings.TrimSpace(cmd.ExtractString("idempotencyKey"))
	}
	if idemKey != "" {
		existing, err := s.store.Query.GetTransferByIdempotencyKey(ctx, postgres.Text(idemKey))
		if err == nil {
			id := existing.ID
			return &core.CommandProcessingResult{ResourceID: &id}, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}

	amt, err := ValidateTransferAmount(rawDec(cmd, "transferAmount", ""))
	if err != nil {
		return nil, err
	}
	currency := strings.ToUpper(strings.TrimSpace(cmd.ExtractString("currencyCode")))
	if len(currency) != 3 {
		currency = "USD"
	}
	fromOffice := derefOrDefault(cmd.ExtractLong("fromOfficeId"), user.Data.OfficeID, 1)
	toOffice := derefOrDefault(cmd.ExtractLong("toOfficeId"), fromOffice, 1)
	fromClient := cmd.ExtractLong("fromClientId")
	toClient := cmd.ExtractLong("toClientId")
	if fromClient == nil || *fromClient <= 0 || toClient == nil || *toClient <= 0 {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.accounttransfer.client.required", "fromClientId and toClientId are required.", "fromClientId"),
			},
		}
	}
	fromSavings := optInt8(cmd.ExtractLong("fromAccountId"))
	toSavings := optInt8(cmd.ExtractLong("toAccountId"))
	fromLoan := optInt8(cmd.ExtractLong("fromLoanAccountId"))
	toLoan := optInt8(cmd.ExtractLong("toLoanAccountId"))
	if fromSavings.Valid == false && fromLoan.Valid == false {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.accounttransfer.source.required", "A source savings or loan account is required.", "fromAccountId"),
			},
		}
	}
	if toSavings.Valid == false && toLoan.Valid == false {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.accounttransfer.destination.required", "A destination savings or loan account is required.", "toAccountId"),
			},
		}
	}

	txDate := time.Now().UTC()
	if td, err := cmd.LocalDate("transferDate"); err != nil {
		return nil, err
	} else if td != nil {
		txDate = *td
	}

	var txID int64
	initialStatus := TransferStatusPending
	if s.saga == nil {
		initialStatus = TransferStatusCompleted
	}
	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		detailsID, err := q.CreateTransferDetails(ctx, postgres.CreateTransferDetailsParams{
			FromOfficeID:         fromOffice,
			FromClientID:         *fromClient,
			FromSavingsAccountID: fromSavings,
			FromLoanAccountID:    fromLoan,
			ToOfficeID:           toOffice,
			ToClientID:           *toClient,
			ToSavingsAccountID:   toSavings,
			ToLoanAccountID:      toLoan,
			TransferType:         transferType,
		})
		if err != nil {
			return err
		}
		tid, err := q.CreateTransferTransaction(ctx, postgres.CreateTransferTransactionParams{
			AccountTransferDetailsID: detailsID,
			TransactionDate:          postgres.Date(txDate),
			CurrencyCode:             currency,
			Amount:                   amt.StringFixed(6),
			Description:              postgres.Text(cmd.ExtractString("transferDescription")),
			IdempotencyKey:           postgres.Text(idemKey),
			Status:                   initialStatus,
		})
		if err != nil {
			return err
		}
		txID = tid
		return nil
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) && idemKey != "" {
			existing, getErr := s.store.Query.GetTransferByIdempotencyKey(ctx, postgres.Text(idemKey))
			if getErr == nil {
				id := existing.ID
				return &core.CommandProcessingResult{ResourceID: &id}, nil
			}
		}
		return nil, err
	}

	if s.saga != nil {
		req := TransferSagaRequest{
			TransferID:           txID,
			IdempotencyKey:       idemKey,
			CurrencyCode:         currency,
			Amount:               amt,
			FromSavingsAccountID: int8Ptr(fromSavings),
			FromLoanAccountID:    int8Ptr(fromLoan),
			ToSavingsAccountID:   int8Ptr(toSavings),
			ToLoanAccountID:      int8Ptr(toLoan),
			TransferType:         transferType,
		}
		if err := s.saga.ExecuteDebitLeg(ctx, req); err != nil {
			_ = s.store.Query.UpdateTransferStatus(ctx, postgres.UpdateTransferStatusParams{ID: txID, Status: TransferStatusFailed})
			return nil, err
		}
		if err := s.saga.ExecuteCreditLeg(ctx, req); err != nil {
			if compErr := s.saga.CompensateDebitLeg(ctx, req); compErr == nil {
				_ = s.store.Query.UpdateTransferStatus(ctx, postgres.UpdateTransferStatusParams{ID: txID, Status: TransferStatusCompensated})
			} else {
				_ = s.store.Query.UpdateTransferStatus(ctx, postgres.UpdateTransferStatusParams{ID: txID, Status: TransferStatusFailed})
			}
			return nil, err
		}
		_ = s.store.Query.UpdateTransferStatus(ctx, postgres.UpdateTransferStatusParams{ID: txID, Status: TransferStatusCompleted})
	}

	return &core.CommandProcessingResult{ResourceID: &txID}, nil
}

func (s *TransferService) UndoTransfer(ctx context.Context, user *security.AuthenticatedUser, id int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("UNDO_ACCOUNTTRANSFER"); err != nil {
		return nil, err
	}
	existing, err := s.store.Query.GetTransferByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.accounttransfer.id.invalid",
				DefaultUserMessage:       "Account transfer not found.",
			}
		}
		return nil, err
	}
	if existing.IsReversed {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.accounttransfer.already.reversed",
			DefaultUserMessage:       "Account transfer is already reversed.",
		}
	}
	if err := s.store.Query.MarkTransferReversed(ctx, id); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func mapTransferRow(id, detailsID int64, txDate pgtype.Date, currency, amount string, desc pgtype.Text, reversed bool, status string,
	fromOffice, fromClient int64, fromSavings, fromLoan pgtype.Int8,
	toOffice, toClient int64, toSavings, toLoan pgtype.Int8, transferType int16) TransferData {
	return TransferData{
		ID:                       id,
		AccountTransferDetailsID: detailsID,
		TransactionDate:          txDate.Time.Format("2006-01-02"),
		CurrencyCode:             currency,
		Amount:                   amount,
		Description:              desc.String,
		Reversed:                 reversed,
		Status:                   status,
		FromOfficeID:             fromOffice,
		FromClientID:             fromClient,
		FromSavingsAccountID:     int8Ptr(fromSavings),
		FromLoanAccountID:        int8Ptr(fromLoan),
		ToOfficeID:               toOffice,
		ToClientID:               toClient,
		ToSavingsAccountID:       int8Ptr(toSavings),
		ToLoanAccountID:          int8Ptr(toLoan),
		TransferType:             transferType,
	}
}

func optInt8(v *int64) pgtype.Int8 {
	if v == nil || *v <= 0 {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	x := v.Int64
	return &x
}

func derefOrDefault(p *int64, fallback, minVal int64) int64 {
	if p != nil && *p > 0 {
		return *p
	}
	if fallback > 0 {
		return fallback
	}
	return minVal
}

func rawDec(cmd *core.JsonCommand, key, fallback string) string {
	v, ok := cmd.Value[key]
	if !ok || v == nil {
		return fallback
	}
	return strings.TrimSpace(fmt.Sprintf("%v", v))
}
