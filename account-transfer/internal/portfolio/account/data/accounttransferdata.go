package data

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// OfficeData mirrors org.apache.fineract.organisation.office.data.OfficeData.
type OfficeData struct {
	ID   *int64 `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// ClientData mirrors org.apache.fineract.portfolio.client.data.ClientData (minimal).
type ClientData struct {
	ID          *int64 `json:"id,omitempty"`
	AccountNo   string `json:"accountNo,omitempty"`
	ExternalID  string `json:"externalId,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	OfficeID    *int64 `json:"officeId,omitempty"`
	OfficeName  string `json:"officeName,omitempty"`
}

// PaymentDetailData mirrors org.apache.fineract.portfolio.paymentdetail.data.PaymentDetailData.
type PaymentDetailData struct {
	ID            *int64  `json:"id,omitempty"`
	PaymentType   *string `json:"paymentType,omitempty"`
	AccountNumber *string `json:"accountNumber,omitempty"`
	CheckNumber   *string `json:"checkNumber,omitempty"`
	RoutingCode   *string `json:"routingCode,omitempty"`
	ReceiptNumber *string `json:"receiptNumber,omitempty"`
	BankNumber    *string `json:"bankNumber,omitempty"`
}

// AccountTransferData mirrors org.apache.fineract.portfolio.account.data.AccountTransferData.
type AccountTransferData struct {
	ID                  *int64                `json:"id,omitempty"`
	Reversed            *bool                 `json:"reversed,omitempty"`
	Currency            *CurrencyData         `json:"currency,omitempty"`
	TransferAmount      *float64              `json:"transferAmount,omitempty"`
	TransferDate        *time.Time            `json:"transferDate,omitempty"`
	TransferTime        *time.Time            `json:"transferTime,omitempty"`
	TransferDescription *string               `json:"transferDescription,omitempty"`
	FromOffice          *OfficeData           `json:"fromOffice,omitempty"`
	FromClient          *ClientData           `json:"fromClient,omitempty"`
	FromAccountType     *core.EnumOptionData  `json:"fromAccountType,omitempty"`
	FromAccount         *PortfolioAccountData `json:"fromAccount,omitempty"`
	ToOffice            *OfficeData           `json:"toOffice,omitempty"`
	ToClient            *ClientData           `json:"toClient,omitempty"`
	ToAccountType       *core.EnumOptionData  `json:"toAccountType,omitempty"`
	ToAccount           *PortfolioAccountData `json:"toAccount,omitempty"`
	PaymentDetailData   *PaymentDetailData    `json:"paymentDetailData,omitempty"`

	FromOfficeOptions      []OfficeData           `json:"fromOfficeOptions,omitempty"`
	FromClientOptions      []ClientData           `json:"fromClientOptions,omitempty"`
	FromAccountTypeOptions []core.EnumOptionData  `json:"fromAccountTypeOptions,omitempty"`
	FromAccountOptions     []PortfolioAccountData `json:"fromAccountOptions,omitempty"`
	ToOfficeOptions        []OfficeData           `json:"toOfficeOptions,omitempty"`
	ToClientOptions        []ClientData           `json:"toClientOptions,omitempty"`
	ToAccountTypeOptions   []core.EnumOptionData  `json:"toAccountTypeOptions,omitempty"`
	ToAccountOptions       []PortfolioAccountData `json:"toAccountOptions,omitempty"`
}

// Page is a generic pagination wrapper.
type Page[T any] struct {
	TotalFilteredRecords int `json:"totalFilteredRecords"`
	PageItems            []T `json:"pageItems"`
}

// SearchParameters mirrors org.apache.fineract.infrastructure.core.service.SearchParameters (minimal).
type SearchParameters struct {
	OfficeID     *int64 `json:"officeId,omitempty"`
	ExternalID   string `json:"externalId,omitempty"`
	Name         string `json:"name,omitempty"`
	Hierarchy    string `json:"hierarchy,omitempty"`
	Firstname    string `json:"firstname,omitempty"`
	Lastname     string `json:"lastname,omitempty"`
	Status       string `json:"status,omitempty"`
	Offset       *int   `json:"offset,omitempty"`
	Limit        *int   `json:"limit,omitempty"`
	OrderBy      string `json:"orderBy,omitempty"`
	SortOrder    string `json:"sortOrder,omitempty"`
	AccountNo    string `json:"accountNo,omitempty"`
	CurrencyCode string `json:"currencyCode,omitempty"`
	StaffID      *int64 `json:"staffId,omitempty"`
	LoanID       *int64 `json:"loanId,omitempty"`
	ClientID     *int64 `json:"clientId,omitempty"`
	SavingsID    *int64 `json:"savingsId,omitempty"`
	ProductID    *int64 `json:"productId,omitempty"`
	CategoryID   *int64 `json:"categoryId,omitempty"`
	LegalForm    *int   `json:"legalForm,omitempty"`
}
