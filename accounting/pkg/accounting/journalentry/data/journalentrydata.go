package data

import (
	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// JournalEntryData mirrors org.apache.fineract.accounting.journalentry.data.JournalEntryData.
type JournalEntryData struct {
	ID                         *int64                 `json:"id,omitempty"`
	OfficeID                   *int64                 `json:"officeId,omitempty"`
	OfficeName                 string                 `json:"officeName,omitempty"`
	GlAccountName              string                 `json:"glAccountName,omitempty"`
	GlAccountID                *int64                 `json:"glAccountId,omitempty"`
	GlAccountCode              string                 `json:"glAccountCode,omitempty"`
	GlAccountType              *core.EnumOptionData   `json:"glAccountType,omitempty"`
	TransactionDate            string                 `json:"transactionDate,omitempty"`
	EntryType                  *core.EnumOptionData   `json:"entryType,omitempty"`
	Amount                     float64                `json:"amount"`
	TransactionID              string                 `json:"transactionId,omitempty"`
	ManualEntry                bool                   `json:"manualEntry"`
	EntityType                 *core.EnumOptionData   `json:"entityType,omitempty"`
	EntityID                   *int64                 `json:"entityId,omitempty"`
	CreatedByUserID            *int64                 `json:"createdByUserId,omitempty"`
	CreatedDate                string                 `json:"createdDate,omitempty"`
	SubmittedOnDate            string                 `json:"submittedOnDate,omitempty"`
	CreatedByUserName          string                 `json:"createdByUserName,omitempty"`
	Comments                   string                 `json:"comments,omitempty"`
	Reversed                   bool                   `json:"reversed"`
	ReferenceNumber            string                 `json:"referenceNumber,omitempty"`
	OfficeRunningBalance       *float64               `json:"officeRunningBalance,omitempty"`
	OrganizationRunningBalance *float64               `json:"organizationRunningBalance,omitempty"`
	RunningBalanceComputed     *bool                  `json:"runningBalanceComputed,omitempty"`
	TransactionDetails         *TransactionDetailData `json:"transactionDetails,omitempty"`
	Currency                   *common.CurrencyData   `json:"currency,omitempty"`
	ExternalAssetOwner         string                 `json:"externalAssetOwner,omitempty"`
}

type TransactionDetailData struct {
	TransactionID   *int64                   `json:"transactionId,omitempty"`
	PaymentDetails  *PaymentDetailData       `json:"paymentDetails,omitempty"`
	NoteData        *NoteData                `json:"noteData,omitempty"`
	TransactionType *TransactionTypeEnumData `json:"transactionType,omitempty"`
}

type PaymentDetailData struct {
	ID            *int64           `json:"id,omitempty"`
	PaymentType   *PaymentTypeData `json:"paymentType,omitempty"`
	AccountNumber string           `json:"accountNumber,omitempty"`
	CheckNumber   string           `json:"checkNumber,omitempty"`
	RoutingCode   string           `json:"routingCode,omitempty"`
	ReceiptNumber string           `json:"receiptNumber,omitempty"`
	BankNumber    string           `json:"bankNumber,omitempty"`
}

type PaymentTypeData struct {
	ID              *int64 `json:"id,omitempty"`
	Name            string `json:"name,omitempty"`
	Description     string `json:"description,omitempty"`
	IsCashPayment   *bool  `json:"isCashPayment,omitempty"`
	Position        *int64 `json:"position,omitempty"`
	CodeName        string `json:"codeName,omitempty"`
	IsSystemDefined *bool  `json:"isSystemDefined,omitempty"`
}

type NoteData struct {
	ID   *int64 `json:"id,omitempty"`
	Note string `json:"note,omitempty"`
}

type TransactionTypeEnumData struct {
	ID    *int64 `json:"id,omitempty"`
	Code  string `json:"code,omitempty"`
	Value string `json:"value,omitempty"`
}

// JournalEntrySource mirrors org.apache.fineract.accounting.journalentry.data.JournalEntrySource.
type JournalEntrySource string

const (
	JournalEntrySourceManual JournalEntrySource = "MANUAL"
	JournalEntrySourceSystem JournalEntrySource = "SYSTEM"
)

// JournalEntryAssociationParametersData mirrors JournalEntryAssociationParametersData.
type JournalEntryAssociationParametersData struct {
	TransactionDetailsRequired bool
	RunningBalanceRequired     bool
}

// JournalEntryListResponse is Fineract's Page<JournalEntryData> JSON shape.
type JournalEntryListResponse struct {
	TotalFilteredRecords int64              `json:"totalFilteredRecords"`
	PageItems            []JournalEntryData `json:"pageItems"`
}
