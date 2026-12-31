package service

import (
	"context"
	"errors"
	"math/big"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	glaccountdata "github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/data"
	glaccountservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/service"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/command"
	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/journalentry/data"
	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/journalentry/exception"
	ruleexception "github.com/jbkolaka/fineract-go/accounting/internal/accounting/rule/exception"
	"github.com/jbkolaka/fineract-go/accounting/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var lastTransactionTime int64

type ListJournalEntriesParams struct {
	OfficeID           *int64
	GlAccountID        *int64
	ManualEntriesOnly  *bool
	EntrySource        *data.JournalEntrySource
	FromDate           *time.Time
	ToDate             *time.Time
	SubmittedFromDate  *time.Time
	SubmittedToDate    *time.Time
	TransactionID      string
	EntityType         *int
	Offset             int
	Limit              int
	RunningBalance     bool
	TransactionDetails bool
	OfficeHierarchy    string
}

type JournalEntryService struct {
	store            *postgres.Store
	glAccountService *glaccountservice.GLAccountService
}

func NewJournalEntryService(store *postgres.Store, glAccountService *glaccountservice.GLAccountService) *JournalEntryService {
	return &JournalEntryService{store: store, glAccountService: glAccountService}
}

func GenerateTransactionID(userID, officeID int64) string {
	now := time.Now().UnixMilli()
	for {
		prev := atomic.LoadInt64(&lastTransactionTime)
		next := now
		if next <= prev {
			next = prev + 1
		}
		if atomic.CompareAndSwapInt64(&lastTransactionTime, prev, next) {
			now = next
			break
		}
	}
	concat := strconv.FormatInt(now, 10) + strconv.FormatInt(userID, 10) + strconv.FormatInt(officeID, 10)
	n := new(big.Int)
	n.SetString(concat, 10)
	return n.Text(16)
}

func (s *JournalEntryService) RetrieveAllJournalEntries(ctx context.Context, p ListJournalEntriesParams) (*data.JournalEntryListResponse, error) {
	limit := p.Limit
	if limit == 0 {
		limit = 10
	}
	if limit < 0 || limit > 100 {
		if limit < 0 {
			limit = 100
		} else if limit > 100 {
			limit = 100
		}
	}
	offset := p.Offset
	if offset < 0 {
		offset = 0
	}
	params := postgres.ListJournalEntriesParams{
		RunningBalance:    p.RunningBalance,
		TransactionID:     postgres.TextPtr(emptyToNilPtr(p.TransactionID)),
		OfficeID:          postgres.Int8Ptr(p.OfficeID),
		Hierarchy:         postgres.TextPtr(emptyToNilPtr(p.OfficeHierarchy)),
		GlAccountID:       postgres.Int8Ptr(p.GlAccountID),
		FromDate:          postgres.DatePtr(p.FromDate),
		ToDate:            postgres.DatePtr(p.ToDate),
		SubmittedFromDate: postgres.DatePtr(p.SubmittedFromDate),
		SubmittedToDate:   postgres.DatePtr(p.SubmittedToDate),
		ManualEntriesOnly: postgres.BoolPtr(p.ManualEntriesOnly),
		Limit:             int32(limit),
		Offset:            int32(offset),
	}
	if p.EntityType != nil && p.ManualEntriesOnly == nil {
		params.EntityType = postgres.Int4Ptr(p.EntityType)
	}
	if p.EntrySource != nil {
		manual := *p.EntrySource == data.JournalEntrySourceManual
		params.EntrySourceManual = postgres.BoolPtr(&manual)
	}
	rows, err := s.store.Query.ListJournalEntries(ctx, params)
	if err != nil {
		return nil, err
	}
	assoc := data.JournalEntryAssociationParametersData{
		TransactionDetailsRequired: p.TransactionDetails,
		RunningBalanceRequired:     p.RunningBalance,
	}
	items := make([]data.JournalEntryData, 0, len(rows))
	var total int64
	for _, row := range rows {
		total = row.TotalCount
		items = append(items, mapJournalRow(row.ID, row.AccountID, row.OfficeID, row.OfficeName, row.GlAccountName,
			row.GlAccountCode, row.Classification, row.EntryDate, row.TypeEnum, row.Amount, row.TransactionID,
			row.ManualEntry, row.EntityTypeEnum, row.EntityID, row.CreatedBy, row.CreatedByUserName,
			row.SubmittedOnDate, row.CreatedOnUtc, row.Comments, row.Reversed, row.ReferenceNumber,
			row.CurrencyCode, row.CurrencyName, row.CurrencyNameCode, row.CurrencyDisplaySymbol,
			row.CurrencyDigits, row.InMultiplesOf, row.RunningBalanceComputed, row.OfficeRunningBalance,
			row.OrganizationRunningBalance, row.PaymentTypeID, row.PaymentTypeName, row.AccountNumber,
			row.CheckNumber, row.RoutingCode, row.ReceiptNumber, row.BankNumber, assoc))
	}
	return &data.JournalEntryListResponse{TotalFilteredRecords: total, PageItems: items}, nil
}

func (s *JournalEntryService) RetrieveGLJournalEntryById(ctx context.Context, id int64, hierarchy string, runningBalance, transactionDetails bool) (*data.JournalEntryData, error) {
	row, err := s.store.Query.GetJournalEntryByID(ctx, postgres.GetJournalEntryByIDParams{
		ID:             id,
		RunningBalance: runningBalance,
		Hierarchy:      postgres.TextPtr(emptyToNilPtr(hierarchy)),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NotFoundByID(id)
		}
		return nil, err
	}
	assoc := data.JournalEntryAssociationParametersData{
		TransactionDetailsRequired: transactionDetails,
		RunningBalanceRequired:     runningBalance,
	}
	item := mapJournalRow(row.ID, row.AccountID, row.OfficeID, row.OfficeName, row.GlAccountName,
		row.GlAccountCode, row.Classification, row.EntryDate, row.TypeEnum, row.Amount, row.TransactionID,
		row.ManualEntry, row.EntityTypeEnum, row.EntityID, row.CreatedBy, row.CreatedByUserName,
		row.SubmittedOnDate, row.CreatedOnUtc, row.Comments, row.Reversed, row.ReferenceNumber,
		row.CurrencyCode, row.CurrencyName, row.CurrencyNameCode, row.CurrencyDisplaySymbol,
		row.CurrencyDigits, row.InMultiplesOf, row.RunningBalanceComputed, row.OfficeRunningBalance,
		row.OrganizationRunningBalance, row.PaymentTypeID, row.PaymentTypeName, row.AccountNumber,
		row.CheckNumber, row.RoutingCode, row.ReceiptNumber, row.BankNumber, assoc)
	return &item, nil
}

func (s *JournalEntryService) CreateJournalEntry(ctx context.Context, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	journalCmd, err := command.FromJson(cmd)
	if err != nil {
		return nil, err
	}
	if err := journalCmd.ValidateForCreate(); err != nil {
		return nil, err
	}
	if _, err := s.store.Query.GetOfficeByID(ctx, *journalCmd.OfficeID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.OfficeNotFound(*journalCmd.OfficeID)
		}
		return nil, err
	}
	if strings.TrimSpace(journalCmd.ExternalAssetOwner) != "" {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.glJournalEntry.asset.externalization.not.enabled",
			DefaultUserMessage:       "GL Journal Entry with Asset Externalization not enabled",
		}
	}
	if err := s.validateBusinessRulesForJournalEntries(ctx, s.store.Query, journalCmd); err != nil {
		return nil, err
	}
	if err := checkDebitAndCreditAccountsDiffer(journalCmd.Credits, journalCmd.Debits); err != nil {
		return nil, err
	}
	if _, err := s.store.Query.GetCurrencyByCode(ctx, journalCmd.CurrencyCode); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.CurrencyNotFound(journalCmd.CurrencyCode)
		}
		return nil, err
	}
	transactionID := GenerateTransactionID(userID, *journalCmd.OfficeID)
	today := time.Now().UTC()
	submittedOn := pgtype.Date{Time: today, Valid: true}
	var result *core.CommandProcessingResult
	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		var paymentDetailID *int64
		if journalCmd.PaymentTypeID != nil {
			if _, err := q.GetPaymentTypeByID(ctx, int32(*journalCmd.PaymentTypeID)); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return exception.PaymentTypeNotFound(*journalCmd.PaymentTypeID)
				}
				return err
			}
			id, err := q.CreatePaymentDetail(ctx, postgres.CreatePaymentDetailParams{
				PaymentTypeID: pgtype.Int4{Int32: int32(*journalCmd.PaymentTypeID), Valid: true},
				AccountNumber: textOrNil(journalCmd.AccountNumber),
				CheckNumber:   textOrNil(journalCmd.CheckNumber),
				ReceiptNumber: textOrNil(journalCmd.ReceiptNumber),
				BankNumber:    textOrNil(journalCmd.BankNumber),
				RoutingCode:   textOrNil(journalCmd.RoutingCode),
			})
			if err != nil {
				return err
			}
			paymentDetailID = &id
		}
		if journalCmd.AccountingRuleID != nil {
			if err := s.saveWithAccountingRule(ctx, q, journalCmd, transactionID, submittedOn, paymentDetailID, userID); err != nil {
				return err
			}
		} else {
			if err := s.saveAllDebitOrCreditEntries(ctx, q, journalCmd, journalCmd.Debits, common.JournalEntryTypeDebit,
				transactionID, submittedOn, paymentDetailID, userID); err != nil {
				return err
			}
			if err := s.saveAllDebitOrCreditEntries(ctx, q, journalCmd, journalCmd.Credits, common.JournalEntryTypeCredit,
				transactionID, submittedOn, paymentDetailID, userID); err != nil {
				return err
			}
		}
		officeID := *journalCmd.OfficeID
		result = &core.CommandProcessingResult{OfficeID: &officeID, TransactionID: transactionID}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *JournalEntryService) saveWithAccountingRule(ctx context.Context, q *postgres.Queries, journalCmd *command.JournalEntryCommand,
	transactionID string, submittedOn pgtype.Date, paymentDetailID *int64, userID int64) error {
	rule, err := q.GetAccountingRuleByID(ctx, *journalCmd.AccountingRuleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ruleexception.NotFound(*journalCmd.AccountingRuleID)
		}
		return err
	}
	ruleID := rule.ID
	creditAccountID := postgres.Int64Value(rule.CreditAccountID)
	if creditAccountID == nil {
		if !journalCmd.CreditsPresent {
			return exception.NoDebitsOrCredits()
		}
		if journalCmd.DebitsPresent {
			if err := checkDebitOrCreditAccountsAreValid(ctx, q, ruleID, journalCmd.Credits, journalCmd.Debits); err != nil {
				return err
			}
			if err := checkDebitAndCreditAmounts(journalCmd.Credits, journalCmd.Debits); err != nil {
				return err
			}
		}
		if err := s.saveAllDebitOrCreditEntries(ctx, q, journalCmd, journalCmd.Credits, common.JournalEntryTypeCredit,
			transactionID, submittedOn, paymentDetailID, userID); err != nil {
			return err
		}
	} else {
		creditAccount, err := s.glAccountService.RetrieveGLAccountById(ctx, *creditAccountID, false)
		if err != nil {
			return err
		}
		if err := validateGLAccountForTransaction(creditAccount); err != nil {
			return err
		}
		if err := validateDebitOrCreditArrayForExistingGLAccount(*creditAccountID, journalCmd.Credits); err != nil {
			return err
		}
		if err := s.saveAllDebitOrCreditEntries(ctx, q, journalCmd, journalCmd.Credits, common.JournalEntryTypeCredit,
			transactionID, submittedOn, paymentDetailID, userID); err != nil {
			return err
		}
	}
	debitAccountID := postgres.Int64Value(rule.DebitAccountID)
	if debitAccountID == nil {
		if !journalCmd.DebitsPresent {
			return exception.NoDebitsOrCredits()
		}
		if journalCmd.CreditsPresent {
			if err := checkDebitOrCreditAccountsAreValid(ctx, q, ruleID, journalCmd.Credits, journalCmd.Debits); err != nil {
				return err
			}
			if err := checkDebitAndCreditAmounts(journalCmd.Credits, journalCmd.Debits); err != nil {
				return err
			}
		}
		if err := s.saveAllDebitOrCreditEntries(ctx, q, journalCmd, journalCmd.Debits, common.JournalEntryTypeDebit,
			transactionID, submittedOn, paymentDetailID, userID); err != nil {
			return err
		}
	} else {
		debitAccount, err := s.glAccountService.RetrieveGLAccountById(ctx, *debitAccountID, false)
		if err != nil {
			return err
		}
		if err := validateGLAccountForTransaction(debitAccount); err != nil {
			return err
		}
		if err := validateDebitOrCreditArrayForExistingGLAccount(*debitAccountID, journalCmd.Debits); err != nil {
			return err
		}
		if err := s.saveAllDebitOrCreditEntries(ctx, q, journalCmd, journalCmd.Debits, common.JournalEntryTypeDebit,
			transactionID, submittedOn, paymentDetailID, userID); err != nil {
			return err
		}
	}
	return nil
}

func (s *JournalEntryService) saveAllDebitOrCreditEntries(ctx context.Context, q *postgres.Queries, journalCmd *command.JournalEntryCommand,
	lines []command.SingleDebitOrCreditEntryCommand, entryType common.JournalEntryType,
	transactionID string, submittedOn pgtype.Date, paymentDetailID *int64, userID int64) error {
	for _, line := range lines {
		glAccount, err := s.glAccountService.RetrieveGLAccountById(ctx, *line.GlAccountID, false)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return exception.GLAccountNotFound(*line.GlAccountID)
			}
			return err
		}
		if err := validateGLAccountForTransaction(glAccount); err != nil {
			return err
		}
		comments := journalCmd.Comments
		if strings.TrimSpace(line.Comments) != "" {
			comments = line.Comments
		}
		_, err = q.CreateJournalEntry(ctx, postgres.CreateJournalEntryParams{
			AccountID:        *line.GlAccountID,
			OfficeID:         *journalCmd.OfficeID,
			CurrencyCode:     journalCmd.CurrencyCode,
			TransactionID:    transactionID,
			ManualEntry:      true,
			EntryDate:        pgtype.Date{Time: dateOnly(*journalCmd.TransactionDate), Valid: true},
			TypeEnum:         int16(entryType),
			Description:      emptyToNil(comments),
			CreatedBy:        pgtype.Int8{Int64: userID, Valid: true},
			RefNum:           textOrNil(journalCmd.ReferenceNumber),
			PaymentDetailsID: postgres.Int8Ptr(paymentDetailID),
			SubmittedOnDate:  submittedOn,
			Amount:           line.Amount.FloatString(6),
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *JournalEntryService) validateBusinessRulesForJournalEntries(ctx context.Context, q *postgres.Queries, journalCmd *command.JournalEntryCommand) error {
	today := dateOnly(time.Now().UTC())
	transactionDate := dateOnly(*journalCmd.TransactionDate)
	if transactionDate.After(today) {
		return exception.FutureDate()
	}
	latest, err := q.GetLatestGLClosureByBranch(ctx, *journalCmd.OfficeID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil && latest.ClosingDate.Valid {
		closing := dateOnly(latest.ClosingDate.Time)
		if !closing.Before(transactionDate) {
			return exception.AccountingClosed(closing.Format("2006-01-02"))
		}
	}
	if !journalCmd.CreditsPresent || len(journalCmd.Credits) == 0 || !journalCmd.DebitsPresent || len(journalCmd.Debits) == 0 {
		return exception.NoDebitsOrCredits()
	}
	return checkDebitAndCreditAmounts(journalCmd.Credits, journalCmd.Debits)
}

func (s *JournalEntryService) RevertJournalEntry(ctx context.Context, transactionID string, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	journalEntries, err := s.store.Query.FindUnReversedManualJournalEntriesByTransactionID(ctx, transactionID)
	if err != nil {
		return nil, err
	}
	reversalComment := cmd.ExtractString("comments")
	v := core.NewDataValidatorBuilder(nil).Resource("GLJournalEntry")
	v.Reset().Parameter("comments").Value(reversalComment).NotExceedingLengthOf(500)
	if v.HasError() {
		return nil, &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	if len(journalEntries) <= 1 {
		return nil, exception.NotFoundByTransactionID(transactionID)
	}
	officeID := journalEntries[0].OfficeID
	reversalTransactionID := GenerateTransactionID(userID, officeID)
	useDefaultComment := strings.TrimSpace(reversalComment) == ""
	entryDate := journalEntries[0].EntryDate
	if entryDate.Valid {
		entryDate = pgtype.Date{Time: dateOnly(entryDate.Time), Valid: true}
	}
	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		latest, err := q.GetLatestGLClosureByBranch(ctx, officeID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && latest.ClosingDate.Valid && entryDate.Valid {
			closing := dateOnly(latest.ClosingDate.Time)
			if !closing.Before(dateOnly(entryDate.Time)) {
				return exception.AccountingClosed(closing.Format("2006-01-02"))
			}
		}
		for _, entry := range journalEntries {
			comment := reversalComment
			if useDefaultComment {
				comment = "Reversal entry for Journal Entry with Entry Id  :" + strconv.FormatInt(entry.ID, 10) +
					" and transaction Id " + entry.TransactionID
			}
			reversalType := common.JournalEntryTypeCredit
			if entry.TypeEnum != int16(common.JournalEntryTypeDebit) {
				reversalType = common.JournalEntryTypeDebit
			}
			newID, err := q.CreateJournalEntry(ctx, postgres.CreateJournalEntryParams{
				AccountID:            entry.AccountID,
				OfficeID:             entry.OfficeID,
				CurrencyCode:         entry.CurrencyCode,
				TransactionID:        reversalTransactionID,
				ManualEntry:          true,
				EntryDate:            entryDate,
				TypeEnum:             int16(reversalType),
				Description:          emptyToNil(comment),
				CreatedBy:            pgtype.Int8{Int64: userID, Valid: true},
				RefNum:               entry.RefNum,
				PaymentDetailsID:     entry.PaymentDetailsID,
				LoanTransactionID:    entry.LoanTransactionID,
				SavingsTransactionID: entry.SavingsTransactionID,
				ClientTransactionID:  entry.ClientTransactionID,
				ShareTransactionID:   entry.ShareTransactionID,
				SubmittedOnDate:      pgtype.Date{Time: dateOnly(time.Now().UTC()), Valid: true},
				Amount:               strconv.FormatFloat(entry.Amount, 'f', -1, 64),
			})
			if err != nil {
				return err
			}
			if err := q.MarkJournalEntryReversed(ctx, postgres.MarkJournalEntryReversedParams{
				ID:             entry.ID,
				ReversalID:     pgtype.Int8{Int64: newID, Valid: true},
				LastModifiedBy: pgtype.Int8{Int64: userID, Valid: true},
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{TransactionID: reversalTransactionID}, nil
}

func validateGLAccountForTransaction(account *glaccountdata.GLAccountData) error {
	if account.Disabled != nil && *account.Disabled {
		return exception.GLAccountDisabled(account.Name, account.GlCode)
	}
	if account.ManualEntriesAllowed != nil && !*account.ManualEntriesAllowed {
		return exception.ManualEntriesNotPermitted(account.Name, account.GlCode)
	}
	return nil
}

func validateDebitOrCreditArrayForExistingGLAccount(glAccountID int64, lines []command.SingleDebitOrCreditEntryCommand) error {
	if len(lines) != 1 {
		return exception.InvalidDebitOrCreditAccounts()
	}
	for _, line := range lines {
		if line.GlAccountID == nil || *line.GlAccountID != glAccountID {
			return exception.InvalidDebitOrCreditAccounts()
		}
	}
	return nil
}

func checkDebitOrCreditAccountsAreValid(ctx context.Context, q *postgres.Queries, ruleID int64, credits, debits []command.SingleDebitOrCreditEntryCommand) error {
	if len(credits) > 0 {
		allowed, err := q.ListAccountsByRuleAndType(ctx, postgres.ListAccountsByRuleAndTypeParams{
			ID: ruleID, AccTypeEnum: int16(common.JournalEntryTypeCredit),
		})
		if err != nil {
			return err
		}
		valid := 0
		for _, acc := range allowed {
			for _, credit := range credits {
				if credit.GlAccountID != nil && *credit.GlAccountID == acc.ID {
					valid++
				}
			}
		}
		if len(credits) != valid {
			return exception.InvalidCredits()
		}
	}
	if len(debits) > 0 {
		allowed, err := q.ListAccountsByRuleAndType(ctx, postgres.ListAccountsByRuleAndTypeParams{
			ID: ruleID, AccTypeEnum: int16(common.JournalEntryTypeDebit),
		})
		if err != nil {
			return err
		}
		valid := 0
		for _, acc := range allowed {
			for _, debit := range debits {
				if debit.GlAccountID != nil && *debit.GlAccountID == acc.ID {
					valid++
				}
			}
		}
		if len(debits) != valid {
			return exception.InvalidDebits()
		}
	}
	return nil
}

func checkDebitAndCreditAmounts(credits, debits []command.SingleDebitOrCreditEntryCommand) error {
	creditsSum := new(big.Rat)
	debitsSum := new(big.Rat)
	for _, credit := range credits {
		if credit.Amount == nil || credit.GlAccountID == nil {
			return exception.EmptyAccountOrAmount()
		}
		creditsSum.Add(creditsSum, credit.Amount)
	}
	for _, debit := range debits {
		if debit.Amount == nil || debit.GlAccountID == nil {
			return exception.EmptyAccountOrAmount()
		}
		debitsSum.Add(debitsSum, debit.Amount)
	}
	if creditsSum.Cmp(debitsSum) != 0 {
		return exception.SumMismatch()
	}
	return nil
}

func checkDebitAndCreditAccountsDiffer(credits, debits []command.SingleDebitOrCreditEntryCommand) error {
	for _, credit := range credits {
		for _, debit := range debits {
			if credit.GlAccountID != nil && debit.GlAccountID != nil && *credit.GlAccountID == *debit.GlAccountID {
				return exception.DebitCreditSameAccount()
			}
		}
	}
	return nil
}

func dateOnly(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

func emptyToNil(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func textOrNil(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func emptyToNilPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func formatDate(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format("2006-01-02")
}

func boolFromAny(v any) *bool {
	if v == nil {
		return nil
	}
	if b, ok := v.(bool); ok {
		return &b
	}
	return nil
}

func int2Value(v pgtype.Int2) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int16)
	return &n
}

func floatFromAny(v any) *float64 {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case float64:
		return &x
	case float32:
		f := float64(x)
		return &f
	case int64:
		f := float64(x)
		return &f
	case pgtype.Float8:
		if x.Valid {
			f := x.Float64
			return &f
		}
	case string:
		if f, err := strconv.ParseFloat(x, 64); err == nil {
			return &f
		}
	}
	return nil
}

func mapJournalRow(id, accountID, officeID int64, officeName, glAccountName, glAccountCode pgtype.Text,
	classification pgtype.Int2, entryDate pgtype.Date, typeEnum int16, amount float64, transactionID string,
	manualEntry bool, entityTypeEnum pgtype.Int2, entityID pgtype.Int8, createdBy pgtype.Int8, createdByUserName pgtype.Text,
	submittedOnDate pgtype.Date, createdOnUtc pgtype.Timestamptz, comments pgtype.Text, reversed bool, referenceNumber pgtype.Text,
	currencyCode, currencyName, currencyNameCode string, currencyDisplaySymbol pgtype.Text, currencyDigits int16,
	inMultiplesOf pgtype.Int2, runningBalanceComputed, officeRunningBalance, organizationRunningBalance any,
	paymentTypeID pgtype.Int4, paymentTypeName pgtype.Text, accountNumber, checkNumber, routingCode, receiptNumber, bankNumber pgtype.Text,
	assoc data.JournalEntryAssociationParametersData) data.JournalEntryData {
	idCopy := id
	accountCopy := accountID
	officeCopy := officeID
	out := data.JournalEntryData{
		ID:                &idCopy,
		OfficeID:          &officeCopy,
		OfficeName:        postgres.StringValue(officeName),
		GlAccountName:     postgres.StringValue(glAccountName),
		GlAccountID:       &accountCopy,
		GlAccountCode:     postgres.StringValue(glAccountCode),
		TransactionDate:   formatDate(entryDate),
		Amount:            amount,
		TransactionID:     transactionID,
		ManualEntry:       manualEntry,
		EntityID:          postgres.Int64Value(entityID),
		CreatedByUserID:   postgres.Int64Value(createdBy),
		CreatedByUserName: postgres.StringValue(createdByUserName),
		SubmittedOnDate:   formatDate(submittedOnDate),
		Comments:          postgres.StringValue(comments),
		Reversed:          reversed,
		ReferenceNumber:   postgres.StringValue(referenceNumber),
		Currency: &common.CurrencyData{
			Code:          currencyCode,
			Name:          currencyName,
			DecimalPlaces: int(currencyDigits),
			InMultiplesOf: int2Value(inMultiplesOf),
			DisplaySymbol: postgres.StringValue(currencyDisplaySymbol),
			NameCode:      currencyNameCode,
		},
	}
	if classification.Valid {
		if accountType, ok := common.GLAccountTypeFromInt(int(classification.Int16)); ok {
			opt := common.GLAccountTypeOption(accountType)
			out.GlAccountType = &opt
		}
	}
	if entryType, ok := common.JournalEntryTypeFromInt(int(typeEnum)); ok {
		opt := common.JournalEntryTypeOption(entryType)
		out.EntryType = &opt
	}
	if entityTypeEnum.Valid {
		if productType, ok := common.PortfolioProductTypeFromInt(int(entityTypeEnum.Int16)); ok {
			opt := common.PortfolioProductTypeOption(productType)
			out.EntityType = &opt
		}
	}
	if createdOnUtc.Valid {
		out.CreatedDate = createdOnUtc.Time.UTC().Format(time.RFC3339)
	}
	if assoc.RunningBalanceRequired {
		out.RunningBalanceComputed = boolFromAny(runningBalanceComputed)
		out.OfficeRunningBalance = floatFromAny(officeRunningBalance)
		out.OrganizationRunningBalance = floatFromAny(organizationRunningBalance)
	}
	if assoc.TransactionDetailsRequired {
		detail := &data.TransactionDetailData{}
		if out.EntityType != nil && transactionID != "" {
			numeric := strings.Map(func(r rune) rune {
				if r >= '0' && r <= '9' {
					return r
				}
				return -1
			}, transactionID)
			if numeric != "" {
				if tx, err := strconv.ParseInt(numeric, 10, 64); err == nil {
					detail.TransactionID = &tx
				}
			}
		}
		if paymentTypeID.Valid {
			ptID := int64(paymentTypeID.Int32)
			detail.PaymentDetails = &data.PaymentDetailData{
				ID: &idCopy,
				PaymentType: &data.PaymentTypeData{
					ID:   &ptID,
					Name: postgres.StringValue(paymentTypeName),
				},
				AccountNumber: postgres.StringValue(accountNumber),
				CheckNumber:   postgres.StringValue(checkNumber),
				RoutingCode:   postgres.StringValue(routingCode),
				ReceiptNumber: postgres.StringValue(receiptNumber),
				BankNumber:    postgres.StringValue(bankNumber),
			}
		}
		out.TransactionDetails = detail
	}
	return out
}
