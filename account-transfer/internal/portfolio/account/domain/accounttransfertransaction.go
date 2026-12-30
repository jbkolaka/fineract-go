package domain

import (
	"time"
)

// MonetaryCurrency embeds currency columns onto m_account_transfer_transaction.
type MonetaryCurrency struct {
	Code          string `db:"currency_code" json:"code"`
	DigitsAfter   int    `db:"currency_digits" json:"digitsAfterDecimal"`
	InMultiplesOf *int   `db:"in_multiples_of" json:"inMultiplesOf,omitempty"`
}

// Money represents a monetary value paired with its currency.
type Money struct {
	Currency MonetaryCurrency
	Amount   float64
}

func (m Money) AmountDefaultedToNullIfZero() *float64 {
	if m.Amount == 0 {
		return nil
	}
	v := m.Amount
	return &v
}

// AccountTransferTransaction maps to the m_account_transfer_transaction table.
type AccountTransferTransaction struct {
	ID                       int64      `db:"id" json:"id"`
	AccountTransferDetailsID *int64     `db:"account_transfer_details_id" json:"accountTransferDetailsId,omitempty"`
	FromSavingsTransactionID *int64     `db:"from_savings_transaction_id" json:"fromSavingsTransactionId,omitempty"`
	ToSavingsTransactionID   *int64     `db:"to_savings_transaction_id" json:"toSavingsTransactionId,omitempty"`
	ToLoanTransactionID      *int64     `db:"to_loan_transaction_id" json:"toLoanTransactionId,omitempty"`
	FromLoanTransactionID    *int64     `db:"from_loan_transaction_id" json:"fromLoanTransactionId,omitempty"`
	PaymentDetailID          *int64     `db:"payment_detail_id" json:"paymentDetailId,omitempty"`
	Reversed                 bool       `db:"is_reversed" json:"reversed"`
	Date                     *time.Time `db:"transaction_date" json:"date,omitempty"`
	TransactionTime          *string    `db:"transaction_time" json:"transactionTime,omitempty"`
	TransactionTimeOffset    *int       `db:"transaction_time_offset" json:"transactionTimeOffset,omitempty"`
	Currency                 MonetaryCurrency
	Amount                   *float64 `db:"amount" json:"amount"`
	Description              string   `db:"description" json:"description,omitempty"`

	// Optional preloaded associations
	AccountTransferDetails *AccountTransferDetails    `db:"-" json:"accountTransferDetails,omitempty"`
	FromSavingsTransaction *SavingsAccountTransaction `db:"-" json:"fromSavingsTransaction,omitempty"`
	ToSavingsTransaction   *SavingsAccountTransaction `db:"-" json:"toSavingsTransaction,omitempty"`
	ToLoanTransaction      *LoanTransaction           `db:"-" json:"toLoanTransaction,omitempty"`
	FromLoanTransaction    *LoanTransaction           `db:"-" json:"fromLoanTransaction,omitempty"`
	PaymentDetail          *PaymentDetail             `db:"-" json:"paymentDetail,omitempty"`
}

// AccountTransferTransactionOption configures optional fields on AccountTransferTransaction.
type AccountTransferTransactionOption func(*AccountTransferTransaction)

func WithTransactionTime(t *time.Time) AccountTransferTransactionOption {
	return func(tx *AccountTransferTransaction) {
		tx.SetTransactionTime(t)
	}
}

func WithPaymentDetail(pd *PaymentDetail) AccountTransferTransactionOption {
	return func(tx *AccountTransferTransaction) {
		tx.PaymentDetail = pd
		if pd != nil {
			tx.PaymentDetailID = &pd.ID
		}
	}
}

func newBaseAccountTransferTransaction(
	details *AccountTransferDetails,
	transactionDate *time.Time,
	transactionAmount Money,
	description string,
	opts ...AccountTransferTransactionOption,
) *AccountTransferTransaction {
	tx := &AccountTransferTransaction{
		AccountTransferDetails: details,
		Reversed:               false,
		Date:                   transactionDate,
		Currency:               transactionAmount.Currency,
		Amount:                 transactionAmount.AmountDefaultedToNullIfZero(),
		Description:            description,
	}
	if details != nil {
		tx.AccountTransferDetailsID = &details.ID
	}
	for _, opt := range opts {
		opt(tx)
	}
	return tx
}

func NewSavingsToSavingsTransferTransaction(
	details *AccountTransferDetails,
	withdrawal *SavingsAccountTransaction,
	deposit *SavingsAccountTransaction,
	transactionDate *time.Time,
	transactionAmount Money,
	description string,
	opts ...AccountTransferTransactionOption,
) *AccountTransferTransaction {
	tx := newBaseAccountTransferTransaction(details, transactionDate, transactionAmount, description, opts...)
	tx.UpdateFromSavingsTransaction(withdrawal)
	tx.UpdateToSavingsTransaction(deposit)
	return tx
}

func NewSavingsToLoanTransferTransaction(
	details *AccountTransferDetails,
	withdrawal *SavingsAccountTransaction,
	loanRepayment *LoanTransaction,
	transactionDate *time.Time,
	transactionAmount Money,
	description string,
	opts ...AccountTransferTransactionOption,
) *AccountTransferTransaction {
	tx := newBaseAccountTransferTransaction(details, transactionDate, transactionAmount, description, opts...)
	tx.UpdateFromSavingsTransaction(withdrawal)
	tx.UpdateToLoanTransaction(loanRepayment)
	return tx
}

func NewLoanToSavingsTransferTransaction(
	details *AccountTransferDetails,
	deposit *SavingsAccountTransaction,
	loanRefund *LoanTransaction,
	transactionDate *time.Time,
	transactionAmount Money,
	description string,
	opts ...AccountTransferTransactionOption,
) *AccountTransferTransaction {
	tx := newBaseAccountTransferTransaction(details, transactionDate, transactionAmount, description, opts...)
	tx.UpdateToSavingsTransaction(deposit)
	tx.FromLoanTransaction = loanRefund
	if loanRefund != nil {
		tx.FromLoanTransactionID = &loanRefund.ID
	}
	return tx
}

func NewLoanToLoanTransferTransaction(
	details *AccountTransferDetails,
	disburseTransaction *LoanTransaction,
	repaymentTransaction *LoanTransaction,
	transactionDate *time.Time,
	transactionAmount Money,
	description string,
	opts ...AccountTransferTransactionOption,
) *AccountTransferTransaction {
	tx := newBaseAccountTransferTransaction(details, transactionDate, transactionAmount, description, opts...)
	tx.FromLoanTransaction = disburseTransaction
	if disburseTransaction != nil {
		tx.FromLoanTransactionID = &disburseTransaction.ID
	}
	tx.UpdateToLoanTransaction(repaymentTransaction)
	return tx
}

// --- Domain Methods ---

// SetTransactionTime stores the local time string (HH:MM:SS) and UTC offset in seconds.
func (tx *AccountTransferTransaction) SetTransactionTime(t *time.Time) {
	if t == nil {
		tx.TransactionTime = nil
		tx.TransactionTimeOffset = nil
		return
	}
	timeStr := t.Format("15:04:05")
	_, offsetSeconds := t.Zone()
	tx.TransactionTime = &timeStr
	tx.TransactionTimeOffset = &offsetSeconds
}

// GetTransactionTime reconstructs a time.Time with the stored UTC offset applied.
func (tx *AccountTransferTransaction) GetTransactionTime() *time.Time {
	if tx.TransactionTime == nil {
		return nil
	}
	parsed, err := time.Parse("15:04:05", *tx.TransactionTime)
	if err != nil {
		return nil
	}
	offset := 0
	if tx.TransactionTimeOffset != nil {
		offset = *tx.TransactionTimeOffset
	}
	loc := time.FixedZone("", offset)
	res := time.Date(0, 1, 1, parsed.Hour(), parsed.Minute(), parsed.Second(), parsed.Nanosecond(), loc)
	return &res
}

func (tx *AccountTransferTransaction) Reverse() {
	tx.Reversed = true
}

func (tx *AccountTransferTransaction) UpdateToLoanTransaction(loanTx *LoanTransaction) {
	tx.ToLoanTransaction = loanTx
	if loanTx != nil {
		tx.ToLoanTransactionID = &loanTx.ID
	} else {
		tx.ToLoanTransactionID = nil
	}
}

func (tx *AccountTransferTransaction) UpdateFromSavingsTransaction(savingsTx *SavingsAccountTransaction) {
	tx.FromSavingsTransaction = savingsTx
	if savingsTx != nil {
		tx.FromSavingsTransactionID = &savingsTx.ID
	} else {
		tx.FromSavingsTransactionID = nil
	}
}

func (tx *AccountTransferTransaction) UpdateToSavingsTransaction(savingsTx *SavingsAccountTransaction) {
	tx.ToSavingsTransaction = savingsTx
	if savingsTx != nil {
		tx.ToSavingsTransactionID = &savingsTx.ID
	} else {
		tx.ToSavingsTransactionID = nil
	}
}
