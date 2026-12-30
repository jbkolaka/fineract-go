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
	StandingStatusActive   int16 = 1
	StandingStatusDisabled int16 = 2
	StandingStatusDeleted  int16 = 3

	RecurrenceFrequencyDays   int16 = 0
	RecurrenceFrequencyWeeks  int16 = 1
	RecurrenceFrequencyMonths int16 = 2
	RecurrenceFrequencyYears  int16 = 3
)

type StandingInstructionData struct {
	ID                       int64  `json:"id"`
	Name                     string `json:"name"`
	AccountTransferDetailsID int64  `json:"accountTransferDetailsId"`
	Priority                 int16  `json:"priority"`
	Status                   int16  `json:"status"`
	InstructionType          int16  `json:"instructionType"`
	Amount                   string `json:"amount"`
	ValidFrom                string `json:"validFrom"`
	ValidTill                string `json:"validTill,omitempty"`
	RecurrenceType           int16  `json:"recurrenceType"`
	RecurrenceFrequency      *int16 `json:"recurrenceFrequency,omitempty"`
	RecurrenceInterval       *int16 `json:"recurrenceInterval,omitempty"`
	LastRunDate              string `json:"lastRunDate,omitempty"`
}

type StandingInstructionHistoryData struct {
	ID                    int64  `json:"id"`
	StandingInstructionID int64  `json:"standingInstructionId"`
	Status                string `json:"status"`
	ExecutionTime         string `json:"executionTime"`
	Amount                string `json:"amount"`
	ErrorLog              string `json:"errorLog,omitempty"`
}

// IsStandingInstructionDue evaluates whether an active instruction is due on businessDate.
func IsStandingInstructionDue(status int16, validFrom time.Time, validTill, lastRunDate *time.Time, frequency, interval int16, businessDate time.Time) bool {
	if status != StandingStatusActive {
		return false
	}
	day := dateOnly(businessDate)
	if day.Before(dateOnly(validFrom)) {
		return false
	}
	if validTill != nil && day.After(dateOnly(*validTill)) {
		return false
	}
	if lastRunDate == nil {
		return true
	}
	last := dateOnly(*lastRunDate)
	if !day.After(last) {
		return false
	}
	if interval <= 0 {
		interval = 1
	}
	var nextDue time.Time
	switch frequency {
	case RecurrenceFrequencyDays:
		nextDue = last.AddDate(0, 0, int(interval))
	case RecurrenceFrequencyWeeks:
		nextDue = last.AddDate(0, 0, int(interval)*7)
	case RecurrenceFrequencyMonths:
		nextDue = last.AddDate(0, int(interval), 0)
	case RecurrenceFrequencyYears:
		nextDue = last.AddDate(int(interval), 0, 0)
	default:
		nextDue = last.AddDate(0, 0, int(interval))
	}
	return !day.Before(nextDue)
}

func dateOnly(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

type StandingInstructionService struct {
	store *postgres.Store
}

func NewStandingInstructionService(store *postgres.Store) *StandingInstructionService {
	return &StandingInstructionService{store: store}
}

func (s *StandingInstructionService) List(ctx context.Context, user *security.AuthenticatedUser) ([]StandingInstructionData, error) {
	if err := user.ValidateHasReadPermission("STANDINGINSTRUCTION"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListStandingInstructions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]StandingInstructionData, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapSIRow(r.ID, r.Name, r.AccountTransferDetailsID, r.Priority, r.Status, r.InstructionType,
			r.Amount, r.ValidFrom, r.ValidTill, r.RecurrenceType, r.RecurrenceFrequency, r.RecurrenceInterval, r.LastRunDate))
	}
	return out, nil
}

func (s *StandingInstructionService) Get(ctx context.Context, user *security.AuthenticatedUser, id int64) (*StandingInstructionData, error) {
	if err := user.ValidateHasReadPermission("STANDINGINSTRUCTION"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetStandingInstructionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.standinginstruction.id.invalid",
				DefaultUserMessage:       "Standing instruction not found.",
			}
		}
		return nil, err
	}
	d := mapSIRow(r.ID, r.Name, r.AccountTransferDetailsID, r.Priority, r.Status, r.InstructionType,
		r.Amount, r.ValidFrom, r.ValidTill, r.RecurrenceType, r.RecurrenceFrequency, r.RecurrenceInterval, r.LastRunDate)
	return &d, nil
}

func (s *StandingInstructionService) Create(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("STANDINGINSTRUCTION"); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(cmd.ExtractString("name"))
	if name == "" {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.standinginstruction.name.required", "name is required.", "name"),
			},
		}
	}
	validFrom := time.Now().UTC()
	if vf, err := cmd.LocalDate("validFrom"); err != nil {
		return nil, err
	} else if vf != nil {
		validFrom = *vf
	}
	var validTill pgtype.Date
	if vt, err := cmd.LocalDate("validTill"); err != nil {
		return nil, err
	} else if vt != nil {
		validTill = postgres.Date(*vt)
	}
	amountStr := rawDec(cmd, "amount", "")
	if amountStr != "" {
		amt, err := core.ParseDecimal(amountStr)
		if err != nil || amt.IsNegative() {
			return nil, &core.PlatformApiDataValidationException{
				Errors: []core.ApiParameterError{
					core.ParameterError("validation.msg.standinginstruction.amount.invalid", "amount must be a non-negative decimal.", "amount", amountStr),
				},
			}
		}
		amountStr = amt.StringFixed(6)
	}

	detailsID := int64(0)
	if did := cmd.ExtractLong("accountTransferDetailsId"); did != nil && *did > 0 {
		detailsID = *did
	} else {
		fromClient := derefOrDefault(cmd.ExtractLong("fromClientId"), 1, 1)
		toClient := derefOrDefault(cmd.ExtractLong("toClientId"), fromClient, 1)
		fromOffice := derefOrDefault(cmd.ExtractLong("fromOfficeId"), user.Data.OfficeID, 1)
		toOffice := derefOrDefault(cmd.ExtractLong("toOfficeId"), fromOffice, 1)
		var err error
		detailsID, err = s.store.Query.CreateTransferDetails(ctx, postgres.CreateTransferDetailsParams{
			FromOfficeID:         fromOffice,
			FromClientID:         fromClient,
			FromSavingsAccountID: optInt8(cmd.ExtractLong("fromAccountId")),
			FromLoanAccountID:    optInt8(cmd.ExtractLong("fromLoanAccountId")),
			ToOfficeID:           toOffice,
			ToClientID:           toClient,
			ToSavingsAccountID:   optInt8(cmd.ExtractLong("toAccountId")),
			ToLoanAccountID:      optInt8(cmd.ExtractLong("toLoanAccountId")),
			TransferType:         TransferTypeAccountTransfer,
		})
		if err != nil {
			return nil, err
		}
	}

	priority := int16(2)
	if p := cmd.ExtractIntegerSansLocale("priority"); p != nil {
		priority = int16(*p)
	}
	status := StandingStatusActive
	if st := cmd.ExtractIntegerSansLocale("status"); st != nil {
		status = int16(*st)
	}
	instType := int16(1)
	if it := cmd.ExtractIntegerSansLocale("instructionType"); it != nil {
		instType = int16(*it)
	}
	recType := int16(1)
	if rt := cmd.ExtractIntegerSansLocale("recurrenceType"); rt != nil {
		recType = int16(*rt)
	}
	var recFreq pgtype.Int2
	if rf := cmd.ExtractIntegerSansLocale("recurrenceFrequency"); rf != nil {
		recFreq = pgtype.Int2{Int16: int16(*rf), Valid: true}
	}
	var recInt pgtype.Int2
	if ri := cmd.ExtractIntegerSansLocale("recurrenceInterval"); ri != nil {
		recInt = pgtype.Int2{Int16: int16(*ri), Valid: true}
	}

	id, err := s.store.Query.CreateStandingInstruction(ctx, postgres.CreateStandingInstructionParams{
		Name:                     name,
		AccountTransferDetailsID: detailsID,
		Priority:                 priority,
		Status:                   status,
		InstructionType:          instType,
		Amount:                   amountStr,
		ValidFrom:                postgres.Date(validFrom),
		ValidTill:                validTill,
		RecurrenceType:           recType,
		RecurrenceFrequency:      recFreq,
		RecurrenceInterval:       recInt,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.standinginstruction.duplicate.name",
				DefaultUserMessage:       "Standing instruction name already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *StandingInstructionService) UpdateStatus(ctx context.Context, user *security.AuthenticatedUser, id int64, command string) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasUpdatePermission("STANDINGINSTRUCTION"); err != nil {
		return nil, err
	}
	var status int16
	switch strings.ToLower(strings.TrimSpace(command)) {
	case "enable", "activate":
		status = StandingStatusActive
	case "disable", "pause":
		status = StandingStatusDisabled
	default:
		return nil, &core.UnrecognizedQueryParamException{Key: "command", Value: command, SupportedValues: []any{"enable", "disable"}}
	}
	if err := s.store.Query.UpdateStandingInstructionStatus(ctx, postgres.UpdateStandingInstructionStatusParams{
		ID: id, Status: status,
	}); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *StandingInstructionService) Delete(ctx context.Context, user *security.AuthenticatedUser, id int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasDeletePermission("STANDINGINSTRUCTION"); err != nil {
		return nil, err
	}
	if err := s.store.Query.DeleteStandingInstruction(ctx, id); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *StandingInstructionService) ListHistory(ctx context.Context, user *security.AuthenticatedUser, instructionID int64, limit, offset int32) ([]StandingInstructionHistoryData, error) {
	if err := user.ValidateHasReadPermission("STANDINGINSTRUCTION"); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.store.Query.ListStandingInstructionHistory(ctx, postgres.ListStandingInstructionHistoryParams{
		Column1: instructionID,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return nil, err
	}
	out := make([]StandingInstructionHistoryData, 0, len(rows))
	for _, r := range rows {
		out = append(out, StandingInstructionHistoryData{
			ID:                    r.ID,
			StandingInstructionID: r.StandingInstructionID,
			Status:                r.Status,
			ExecutionTime:         r.ExecutionTime.Time.UTC().Format(time.RFC3339),
			Amount:                r.Amount,
			ErrorLog:              r.ErrorLog.String,
		})
	}
	return out, nil
}

func mapSIRow(id int64, name string, detailsID int64, priority, status, instType int16, amount string,
	validFrom, validTill pgtype.Date, recType int16, recFreq, recInt pgtype.Int2, lastRun pgtype.Date) StandingInstructionData {
	d := StandingInstructionData{
		ID:                       id,
		Name:                     name,
		AccountTransferDetailsID: detailsID,
		Priority:                 priority,
		Status:                   status,
		InstructionType:          instType,
		Amount:                   amount,
		ValidFrom:                validFrom.Time.Format("2006-01-02"),
		RecurrenceType:           recType,
	}
	if validTill.Valid {
		d.ValidTill = validTill.Time.Format("2006-01-02")
	}
	if recFreq.Valid {
		v := recFreq.Int16
		d.RecurrenceFrequency = &v
	}
	if recInt.Valid {
		v := recInt.Int16
		d.RecurrenceInterval = &v
	}
	if lastRun.Valid {
		d.LastRunDate = lastRun.Time.Format("2006-01-02")
	}
	return d
}
