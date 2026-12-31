package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jbkolaka/fineract-go/savings-shares/internal/store/postgres"
)

const (
	SavingsStatusPending  int32 = 100
	SavingsStatusApproved int32 = 200
	SavingsStatusActive   int32 = 300
	SavingsStatusClosed   int32 = 600

	TxTypeDeposit         int16 = 1
	TxTypeWithdrawal      int16 = 2
	TxTypeInterestPosting int16 = 3
)

type SavingsProductData struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	ShortName      string `json:"shortName"`
	CurrencyCode   string `json:"currencyCode"`
	InterestRate   string `json:"nominalAnnualInterestRate"`
	AllowOverdraft bool   `json:"allowOverdraft"`
	OverdraftLimit string `json:"overdraftLimit"`
}

type SavingsAccountData struct {
	ID               int64  `json:"id"`
	AccountNo        string `json:"accountNo"`
	ExternalID       string `json:"externalId,omitempty"`
	ClientID         *int64 `json:"clientId,omitempty"`
	ProductID        int64  `json:"productId"`
	OfficeID         int64  `json:"officeId"`
	Status           int32  `json:"status"`
	CurrencyCode     string `json:"currencyCode"`
	Balance          string `json:"accountBalance"`
	TotalDeposits    string `json:"totalDeposits"`
	TotalWithdrawals string `json:"totalWithdrawals"`
}

type SavingsTxData struct {
	ID             int64  `json:"id"`
	Type           int16  `json:"transactionType"`
	Date           string `json:"date"`
	Amount         string `json:"amount"`
	RunningBalance string `json:"runningBalance"`
	Reversed       bool   `json:"reversed"`
}

// CalculateDailyBalanceInterest computes exact simple daily-balance interest for a number of days.
func CalculateDailyBalanceInterest(balance, annualRatePct core.Decimal, days, daysInYear, scale int) (core.Decimal, error) {
	if !balance.IsPositive() || !annualRatePct.IsPositive() || days <= 0 {
		return core.ZeroDecimal(), nil
	}
	if daysInYear <= 0 {
		daysInYear = 365
	}
	hundred := core.DecimalFromInt64(100)
	dailyRate, err := annualRatePct.Div(hundred.Mul(core.DecimalFromInt64(int64(daysInYear))))
	if err != nil {
		return core.Decimal{}, err
	}
	return balance.Mul(dailyRate).Mul(core.DecimalFromInt64(int64(days))).Round(scale, core.RoundingHalfEven), nil
}

// ApplySavingsBalanceChange checks overdraft/insufficient-balance invariants using exact decimals.
func ApplySavingsBalanceChange(balance, amount, overdraftLimit core.Decimal, allowOverdraft bool, isWithdrawal bool) (core.Decimal, error) {
	if !amount.IsPositive() {
		return core.Decimal{}, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.savings.amount.must.be.positive", "Transaction amount must be positive.", "transactionAmount"),
		}}
	}
	if !isWithdrawal {
		return balance.Add(amount), nil
	}
	next := balance.Sub(amount)
	floor := core.ZeroDecimal()
	if allowOverdraft {
		floor = overdraftLimit.Neg()
	}
	if next.Cmp(floor) < 0 {
		return core.Decimal{}, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.savingsaccount.transaction.insufficient.account.balance",
			DefaultUserMessage:       "Insufficient funds in account.",
		}
	}
	return next, nil
}

type SavingsService struct {
	store *postgres.Store
}

func NewSavingsService(store *postgres.Store) *SavingsService {
	return &SavingsService{store: store}
}

func (s *SavingsService) ListProducts(ctx context.Context, user *security.AuthenticatedUser) ([]SavingsProductData, error) {
	if err := user.ValidateHasReadPermission("SAVINGSPRODUCT"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListSavingsProducts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SavingsProductData, 0, len(rows))
	for _, r := range rows {
		out = append(out, SavingsProductData{
			ID: r.ID, Name: r.Name, ShortName: r.ShortName, CurrencyCode: r.CurrencyCode,
			InterestRate: r.InterestRate, AllowOverdraft: r.AllowOverdraft, OverdraftLimit: r.OverdraftLimit,
		})
	}
	return out, nil
}

func (s *SavingsService) CreateProduct(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("SAVINGSPRODUCT"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	shortName := cmd.ExtractString("shortName")
	currency := strings.ToUpper(cmd.ExtractString("currencyCode"))
	if name == "" || shortName == "" || currency == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.savingsproduct.required", "name, shortName, and currencyCode are required.", "name"),
		}}
	}
	rateStr := rawDec(cmd, "nominalAnnualInterestRate", "0")
	rate, err := core.ParseDecimal(rateStr)
	if err != nil || rate.IsNegative() {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.savingsproduct.rate.invalid", "Invalid interest rate.", "nominalAnnualInterestRate"),
		}}
	}
	odLimit, err := core.ParseDecimal(rawDec(cmd, "overdraftLimit", "0"))
	if err != nil || odLimit.IsNegative() {
		odLimit = core.ZeroDecimal()
	}
	digits := int16(2)
	if d := cmd.ExtractIntegerSansLocale("digitsAfterDecimal"); d != nil {
		digits = int16(*d)
	}
	accType := int16(1)
	if a := cmd.ExtractIntegerSansLocale("accountingRule"); a != nil {
		accType = int16(*a)
	}
	id, err := s.store.Query.CreateSavingsProduct(ctx, postgres.CreateSavingsProductParams{
		Name: name, ShortName: shortName, Description: postgres.Text(cmd.ExtractString("description")),
		CurrencyCode: currency, CurrencyDigits: digits, InterestRate: rate.StringFixed(6),
		AllowOverdraft: cmd.BooleanPrimitiveValueOfParameterNamed("allowOverdraft"),
		OverdraftLimit: odLimit.StringFixed(6), AccountingType: accType,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.savingsproduct.duplicate", DefaultUserMessage: "Savings product name or shortName already exists."}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *SavingsService) ListAccounts(ctx context.Context, user *security.AuthenticatedUser) ([]SavingsAccountData, error) {
	if err := user.ValidateHasReadPermission("SAVINGSACCOUNT"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListSavingsAccounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SavingsAccountData, 0, len(rows))
	for _, r := range rows {
		d := SavingsAccountData{
			ID: r.ID, AccountNo: r.AccountNo, ExternalID: r.ExternalID.String,
			ProductID: r.ProductID, OfficeID: r.OfficeID, Status: r.StatusEnum,
			CurrencyCode: r.CurrencyCode, Balance: r.Balance,
			TotalDeposits: r.TotalDeposits, TotalWithdrawals: r.TotalWithdrawals,
		}
		if r.ClientID.Valid {
			v := r.ClientID.Int64
			d.ClientID = &v
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *SavingsService) GetAccount(ctx context.Context, user *security.AuthenticatedUser, id int64) (*SavingsAccountData, error) {
	if err := user.ValidateHasReadPermission("SAVINGSACCOUNT"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetSavingsAccountByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.savingsaccount.id.invalid", DefaultUserMessage: "Savings account not found."}
		}
		return nil, err
	}
	d := &SavingsAccountData{
		ID: r.ID, AccountNo: r.AccountNo, ExternalID: r.ExternalID.String,
		ProductID: r.ProductID, OfficeID: r.OfficeID, Status: r.StatusEnum,
		CurrencyCode: r.CurrencyCode, Balance: r.Balance,
		TotalDeposits: r.TotalDeposits, TotalWithdrawals: r.TotalWithdrawals,
	}
	if r.ClientID.Valid {
		v := r.ClientID.Int64
		d.ClientID = &v
	}
	return d, nil
}

func (s *SavingsService) CreateAccount(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("SAVINGSACCOUNT"); err != nil {
		return nil, err
	}
	prodID := cmd.ExtractLong("productId")
	clientID := cmd.ExtractLong("clientId")
	if prodID == nil || *prodID <= 0 || clientID == nil || *clientID <= 0 {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.savingsaccount.required", "productId and clientId are required.", "productId"),
		}}
	}
	prod, err := s.store.Query.GetSavingsProductByID(ctx, *prodID)
	if err != nil {
		return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.savingsproduct.id.invalid", DefaultUserMessage: "Savings product not found."}
	}
	subDate := time.Now().UTC()
	if sd, err := cmd.LocalDate("submittedOnDate"); err != nil {
		return nil, err
	} else if sd != nil {
		subDate = *sd
	}
	officeID := user.Data.OfficeID
	if officeID <= 0 {
		officeID = 1
	}
	var id int64
	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		tempAcc := fmt.Sprintf("TMP-%d", time.Now().UnixNano())
		aid, err := q.CreateSavingsAccount(ctx, postgres.CreateSavingsAccountParams{
			AccountNo:       tempAcc,
			ExternalID:      postgres.Text(cmd.ExtractString("externalId")),
			ClientID:        pgtype.Int8{Int64: *clientID, Valid: true},
			ProductID:       prod.ID,
			OfficeID:        officeID,
			StatusEnum:      SavingsStatusPending,
			CurrencyCode:    prod.CurrencyCode,
			CurrencyDigits:  prod.CurrencyDigits,
			InterestRate:    prod.InterestRate,
			AllowOverdraft:  prod.AllowOverdraft,
			OverdraftLimit:  prod.OverdraftLimit,
			SubmittedonDate: postgres.Date(subDate),
		})
		if err != nil {
			return err
		}
		id = aid
		return q.UpdateSavingsAccountNo(ctx, postgres.UpdateSavingsAccountNoParams{
			ID:        aid,
			AccountNo: core.FormatAccountNumber(aid, ""),
		})
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{SavingsID: &id, ResourceID: &id, ClientID: clientID}, nil
}

func (s *SavingsService) TransitionStatus(ctx context.Context, user *security.AuthenticatedUser, id int64, command string) (*core.CommandProcessingResult, error) {
	now := postgres.Date(time.Now().UTC())
	params := postgres.UpdateSavingsAccountStatusParams{ID: id}
	switch strings.ToLower(command) {
	case "approve":
		if err := user.ValidateHasPermissionTo("APPROVE_SAVINGSACCOUNT"); err != nil {
			return nil, err
		}
		params.StatusEnum = SavingsStatusApproved
		params.ApprovedonDate = now
	case "activate":
		if err := user.ValidateHasPermissionTo("ACTIVATE_SAVINGSACCOUNT"); err != nil {
			return nil, err
		}
		params.StatusEnum = SavingsStatusActive
		params.ActivatedonDate = now
	case "close":
		if err := user.ValidateHasPermissionTo("CLOSE_SAVINGSACCOUNT"); err != nil {
			return nil, err
		}
		params.StatusEnum = SavingsStatusClosed
		params.ClosedonDate = now
	default:
		return nil, &core.UnrecognizedQueryParamException{Key: "command", Value: command, SupportedValues: []any{"approve", "activate", "close"}}
	}
	if err := s.store.Query.UpdateSavingsAccountStatus(ctx, params); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{SavingsID: &id, ResourceID: &id}, nil
}

func (s *SavingsService) PostTransaction(ctx context.Context, user *security.AuthenticatedUser, id int64, command string, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	isWithdrawal := strings.EqualFold(command, "withdrawal")
	if isWithdrawal {
		if err := user.ValidateHasPermissionTo("WITHDRAWAL_SAVINGSACCOUNT"); err != nil {
			return nil, err
		}
	} else if strings.EqualFold(command, "deposit") {
		if err := user.ValidateHasPermissionTo("DEPOSIT_SAVINGSACCOUNT"); err != nil {
			return nil, err
		}
	} else {
		return nil, &core.UnrecognizedQueryParamException{Key: "command", Value: command, SupportedValues: []any{"deposit", "withdrawal"}}
	}
	amt, err := core.ParseDecimal(rawDec(cmd, "transactionAmount", ""))
	if err != nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.savings.amount.invalid", "Invalid transactionAmount.", "transactionAmount"),
		}}
	}
	txDate := time.Now().UTC()
	if td, err := cmd.LocalDate("transactionDate"); err != nil {
		return nil, err
	} else if td != nil {
		txDate = *td
	}
	var txID int64
	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		acct, err := q.GetSavingsAccountForUpdate(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.savingsaccount.id.invalid", DefaultUserMessage: "Savings account not found."}
			}
			return err
		}
		if acct.StatusEnum != SavingsStatusActive {
			return &core.PlatformDomainRuleException{
				GlobalisationMessageCode: "error.msg.savingsaccount.not.active",
				DefaultUserMessage:       "Savings account must be active to post transactions.",
			}
		}
		bal, _ := core.ParseDecimal(acct.Balance)
		od, _ := core.ParseDecimal(acct.OverdraftLimit)
		totDep, _ := core.ParseDecimal(acct.TotalDeposits)
		totWdr, _ := core.ParseDecimal(acct.TotalWithdrawals)

		nextBal, err := ApplySavingsBalanceChange(bal, amt, od, acct.AllowOverdraft, isWithdrawal)
		if err != nil {
			return err
		}
		txType := TxTypeDeposit
		if isWithdrawal {
			txType = TxTypeWithdrawal
			totWdr = totWdr.Add(amt)
		} else {
			totDep = totDep.Add(amt)
		}
		if err := q.UpdateSavingsBalances(ctx, postgres.UpdateSavingsBalancesParams{
			ID:               id,
			Balance:          nextBal.StringFixed(6),
			TotalDeposits:    totDep.StringFixed(6),
			TotalWithdrawals: totWdr.StringFixed(6),
		}); err != nil {
			return err
		}
		tid, err := q.CreateSavingsTransaction(ctx, postgres.CreateSavingsTransactionParams{
			SavingsAccountID: id,
			OfficeID:         acct.OfficeID,
			TransactionTypeEnum: txType,
			TransactionDate:  postgres.Date(txDate),
			Amount:           amt.StringFixed(6),
			RunningBalance:   nextBal.StringFixed(6),
			ExternalID:       postgres.Text(cmd.ExtractString("externalId")),
			Note:             postgres.Text(cmd.ExtractString("note")),
		})
		if err != nil {
			return err
		}
		txID = tid
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{SavingsID: &id, ResourceID: &txID}, nil
}

func (s *SavingsService) ListTransactions(ctx context.Context, user *security.AuthenticatedUser, id int64) ([]SavingsTxData, error) {
	if err := user.ValidateHasReadPermission("SAVINGSACCOUNT"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListSavingsTransactions(ctx, id)
	if err != nil {
		return nil, err
	}
	out := make([]SavingsTxData, 0, len(rows))
	for _, r := range rows {
		out = append(out, SavingsTxData{
			ID: r.ID, Type: r.TransactionTypeEnum, Date: r.TransactionDate.Time.Format("2006-01-02"),
			Amount: r.Amount, RunningBalance: r.RunningBalance, Reversed: r.IsReversed,
		})
	}
	return out, nil
}

func rawDec(cmd *core.JsonCommand, key, fallback string) string {
	v, ok := cmd.Value[key]
	if !ok || v == nil {
		return fallback
	}
	return strings.TrimSpace(fmt.Sprintf("%v", v))
}
