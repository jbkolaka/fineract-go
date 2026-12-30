package domain

// Minimal placeholder entities referenced by account-transfer domain/data code.
// These are owned by other bounded contexts; only the fields needed here are kept.

type Office struct {
	ID   int64  `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

type Client struct {
	ID        int64  `db:"id" json:"id"`
	OfficeID  int64  `db:"office_id" json:"officeId"`
	AccountNo string `db:"account_no" json:"accountNo"`
}

type SavingsAccount struct {
	ID int64 `db:"id" json:"id"`
}

type Loan struct {
	ID int64 `db:"id" json:"id"`
}

type SavingsAccountTransaction struct {
	ID int64 `db:"id" json:"id"`
}

type LoanTransaction struct {
	ID int64 `db:"id" json:"id"`
}

type PaymentDetail struct {
	ID int64 `db:"id" json:"id"`
}

// AccountAssociations maps to m_portfolio_account_associations.
type AccountAssociations struct {
	ID                   int64           `db:"id" json:"id"`
	LoanAccount          *Loan           `db:"-" json:"loanAccount,omitempty"`
	SavingsAccount       *SavingsAccount `db:"-" json:"savingsAccount,omitempty"`
	LinkedLoanAccount    *Loan           `db:"-" json:"linkedLoanAccount,omitempty"`
	LinkedSavingsAccount *SavingsAccount `db:"-" json:"linkedSavingsAccount,omitempty"`
	AssociationType      *int            `db:"association_type_enum" json:"associationType,omitempty"`
	Active               bool            `db:"is_active" json:"active"`
}
